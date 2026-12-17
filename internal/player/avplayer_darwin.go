//go:build darwin

package player

import (
	"errors"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	avfOnce sync.Once
	avfErr  error

	objcPoolPush func() uintptr
	objcPoolPop  func(uintptr)

	selStringWithUTF8  objc.SEL
	selFileURLWithPath objc.SEL
	selAlloc           objc.SEL
	selInitWithURL     objc.SEL
	selPrepareToPlay   objc.SEL
	selPlay            objc.SEL
	selPause           objc.SEL
	selStop            objc.SEL
	selRelease         objc.SEL
	selIsPlaying       objc.SEL
	selDuration        objc.SEL
	selCurrentTime     objc.SEL
	selSetCurrentTime  objc.SEL
	selSetVolume       objc.SEL
)

func loadAVFoundation() error {
	avfOnce.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
			avfErr = err
			return
		}
		objcLib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			avfErr = err
			return
		}
		purego.RegisterLibFunc(&objcPoolPush, objcLib, "objc_autoreleasePoolPush")
		purego.RegisterLibFunc(&objcPoolPop, objcLib, "objc_autoreleasePoolPop")

		selStringWithUTF8 = objc.RegisterName("stringWithUTF8String:")
		selFileURLWithPath = objc.RegisterName("fileURLWithPath:")
		selAlloc = objc.RegisterName("alloc")
		selInitWithURL = objc.RegisterName("initWithContentsOfURL:error:")
		selPrepareToPlay = objc.RegisterName("prepareToPlay")
		selPlay = objc.RegisterName("play")
		selPause = objc.RegisterName("pause")
		selStop = objc.RegisterName("stop")
		selRelease = objc.RegisterName("release")
		selIsPlaying = objc.RegisterName("isPlaying")
		selDuration = objc.RegisterName("duration")
		selCurrentTime = objc.RegisterName("currentTime")
		selSetCurrentTime = objc.RegisterName("setCurrentTime:")
		selSetVolume = objc.RegisterName("setVolume:")
	})
	return avfErr
}

// avAudioOut plays local audio files directly via macOS native AVAudioPlayer
// (CoreAudio / AudioToolbox hardware-accelerated decoders), keeping playback
// CPU around ~0.5–1.5% instead of pure-Go decoding & resampling.
type avAudioOut struct {
	mu       sync.Mutex
	pl       objc.ID
	dur      time.Duration
	closed   bool
	wantPlay bool
	onEnd    func()
	endTimer *time.Timer
	endGen   int
}

// withAutoreleasePool pins the goroutine to its OS thread while an Objective-C
// autorelease pool is active. Push/Pop touch pthread-local storage, so letting
// the Go scheduler migrate the goroutine between them causes SIGSEGV on Pop.
func withAutoreleasePool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objcPoolPush()
	defer objcPoolPop(pool)
	fn()
}

func openNativePlayer(path string) (audioOut, error) {
	if err := loadAVFoundation(); err != nil {
		return nil, err
	}
	var (
		out audioOut
		err error
	)
	withAutoreleasePool(func() {
		nsPath := objc.ID(objc.GetClass("NSString")).Send(selStringWithUTF8, path)
		if nsPath == 0 {
			err = errors.New("avplayer: failed to create NSString")
			return
		}
		nsURL := objc.ID(objc.GetClass("NSURL")).Send(selFileURLWithPath, nsPath)
		if nsURL == 0 {
			err = errors.New("avplayer: failed to create NSURL")
			return
		}
		alloc := objc.ID(objc.GetClass("AVAudioPlayer")).Send(selAlloc)
		var nsErr objc.ID
		pl := alloc.Send(selInitWithURL, nsURL, unsafe.Pointer(&nsErr))
		if pl == 0 {
			err = errors.New("avplayer: format not supported natively")
			return
		}
		pl.Send(selPrepareToPlay)
		durSec := objc.Send[float64](pl, selDuration)
		out = &avAudioOut{
			pl:  pl,
			dur: time.Duration(durSec * float64(time.Second)),
		}
	})
	return out, err
}

func (a *avAudioOut) Play() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.pl == 0 {
		return
	}
	a.wantPlay = true
	a.pl.Send(selPlay)
	a.scheduleEndLocked()
}

func (a *avAudioOut) Pause() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.pl == 0 {
		return
	}
	a.wantPlay = false
	a.cancelEndLocked()
	a.pl.Send(selPause)
}

func (a *avAudioOut) Playing() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.pl == 0 {
		return false
	}
	return objc.Send[bool](a.pl, selIsPlaying)
}

func (a *avAudioOut) Seek(d time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.pl == 0 {
		return
	}
	sec := max(0.0, d.Seconds())
	if a.dur > 0 && sec > a.dur.Seconds() {
		sec = a.dur.Seconds()
	}
	a.pl.Send(selSetCurrentTime, sec)
	if a.wantPlay {
		a.scheduleEndLocked()
	}
}

func (a *avAudioOut) Position() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.pl == 0 {
		return 0
	}
	sec := objc.Send[float64](a.pl, selCurrentTime)
	if sec < 0 {
		sec = 0
	}
	return time.Duration(sec * float64(time.Second))
}

func (a *avAudioOut) Duration() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.dur
}

func (a *avAudioOut) SetVolume(v float64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed || a.pl == 0 {
		return
	}
	a.pl.Send(selSetVolume, float32(min(1, max(0, v))))
}

func (a *avAudioOut) OnEnd(fn func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.onEnd = fn
	if a.wantPlay {
		a.scheduleEndLocked()
	}
}

func (a *avAudioOut) Close() {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return
	}
	a.closed = true
	a.wantPlay = false
	a.cancelEndLocked()
	pl := a.pl
	a.pl = 0
	a.mu.Unlock()

	if pl != 0 {
		withAutoreleasePool(func() {
			pl.Send(selStop)
			pl.Send(selRelease)
		})
	}
}

func (a *avAudioOut) cancelEndLocked() {
	a.endGen++
	if a.endTimer != nil {
		a.endTimer.Stop()
		a.endTimer = nil
	}
}

// scheduleEndLocked arms a single one-shot timer for the remaining track
// duration so end-of-track detection uses zero polling CPU.
func (a *avAudioOut) scheduleEndLocked() {
	a.cancelEndLocked()
	if a.closed || !a.wantPlay || a.dur <= 0 || a.pl == 0 {
		return
	}
	cur := time.Duration(objc.Send[float64](a.pl, selCurrentTime) * float64(time.Second))
	rem := a.dur - cur + 60*time.Millisecond
	if rem < 80*time.Millisecond {
		rem = 80 * time.Millisecond
	}
	gen := a.endGen
	a.endTimer = time.AfterFunc(rem, func() {
		a.checkEnded(gen)
	})
}

func (a *avAudioOut) checkEnded(gen int) {
	a.mu.Lock()
	if a.closed || !a.wantPlay || a.endGen != gen || a.pl == 0 {
		a.mu.Unlock()
		return
	}
	playing := objc.Send[bool](a.pl, selIsPlaying)
	if playing {
		// Still playing (minor clock drift); re-arm for remaining time.
		a.scheduleEndLocked()
		a.mu.Unlock()
		return
	}
	a.wantPlay = false
	a.endTimer = nil
	fn := a.onEnd
	a.mu.Unlock()
	if fn != nil {
		fn()
	}
}
