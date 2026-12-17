package player

import (
	"math"
	"math/rand/v2"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"

	"lark/internal/local"
	"lark/internal/lyrics"
	"lark/internal/music"
)

type RepeatMode int

const (
	RepeatOff RepeatMode = iota
	RepeatAll
	RepeatOne
)

// audioOut abstracts the playback engine so macOS can use native
// AVAudioPlayer (CoreAudio/AudioToolbox) while unsupported formats (e.g. OGG)
// fall back seamlessly to mygo/audio.
type audioOut interface {
	Play()
	Pause()
	Playing() bool
	Seek(time.Duration)
	Position() time.Duration
	Duration() time.Duration
	SetVolume(float64)
	OnEnd(func())
	Close()
}

type mygoOut struct {
	*audio.Player
}

func (m *mygoOut) SetVolume(v float64) { m.Player.SetVolume(v) }
func (m *mygoOut) OnEnd(fn func())     { m.Player.OnEnd(fn) }

// Player plays a queue of local tracks with click-free fading, ReplayGain,
// lyrics loading, and OS media controls (macOS Now Playing).
type Player struct {
	post      func(func())
	Source    *local.Source
	Normalize func() bool
	Changed   func()
	OnState   func()

	queue   []music.Track
	order   []int
	at      int
	shuffle bool
	repeat  RepeatMode
	volume  float64

	track   *music.Track
	out     audioOut
	stream  stream
	info    *music.Stream
	fade    fader
	gain    float64
	loading bool
	playing bool
	err     string
	gen     int

	lyrics       []lyrics.Line
	lyricsLoaded bool

	pending  time.Duration
	seeking  bool
	seekTo   time.Duration
	seekGen  int
	posGen   int
	recorded string
}

func New(post func(func()), src *local.Source) *Player {
	p := &Player{post: post, Source: src, at: -1, volume: 0.8, gain: 1}
	mygo.NowPlaying.OnCommand(func(cmd mygo.MediaCommand, pos time.Duration) {
		p.post(func() {
			switch cmd {
			case mygo.MediaPlay, mygo.MediaPause:
				if (cmd == mygo.MediaPlay) != p.playing {
					p.TogglePlay()
				}
			case mygo.MediaNext:
				p.Next()
			case mygo.MediaPrevious:
				p.Prev()
			case mygo.MediaSeek:
				p.Seek(pos)
			}
		})
	})
	return p
}

func (p *Player) stateChanged() {
	if p.OnState != nil {
		p.OnState()
	}
}

func (p *Player) sync() {
	if p.Changed != nil {
		defer p.Changed()
	}
	defer p.stateChanged()
	if p.track == nil {
		mygo.NowPlaying.Clear()
		return
	}
	state := mygo.PlaybackPaused
	if p.playing {
		state = mygo.PlaybackPlaying
	}
	mygo.NowPlaying.SetPlayback(state, p.Position())
}

func (p *Player) announce(t *music.Track, artwork []byte) {
	state := mygo.PlaybackPaused
	if p.playing {
		state = mygo.PlaybackPlaying
	}
	mygo.NowPlaying.Set(mygo.NowPlayingInfo{
		Title:    t.Name,
		Artist:   t.ArtistNames(),
		Album:    t.Album.Name,
		Artwork:  artwork,
		Duration: t.Length(),
		Position: p.Position(),
		State:    state,
		Commands: mygo.MediaPlay | mygo.MediaPause | mygo.MediaNext | mygo.MediaPrevious | mygo.MediaSeek,
	})
}

func (p *Player) ended() {
	if p.repeat == RepeatOne {
		p.out.Seek(0)
		p.out.Play()
		p.stateChanged()
		return
	}
	if p.at+1 >= len(p.order) && p.repeat == RepeatOff {
		p.playing = false
		p.sync()
		return
	}
	p.Next()
}

func (p *Player) PlayQueue(tracks []music.Track, start int) {
	p.playQueue(tracks, start, forward)
}

func (p *Player) PlayTrack(tracks []music.Track, i int) {
	p.playQueue(tracks, i, stay)
}

func (p *Player) PlayShuffled(tracks []music.Track) {
	p.shuffle = true
	p.playQueue(tracks, -1, forward)
}

func (p *Player) playQueue(tracks []music.Track, start, dir int) {
	if len(tracks) == 0 {
		return
	}
	start = min(start, len(tracks)-1)
	p.queue = append([]music.Track(nil), tracks...)
	p.order = make([]int, len(p.queue))
	for i := range p.order {
		p.order[i] = i
	}
	if p.shuffle {
		p.shuffleOrder(start)
		start = 0
	}
	p.loadSkipping(max(start, 0), 0, dir, true, 0)
}

func (p *Player) shuffleOrder(first int) {
	rand.Shuffle(len(p.order), func(i, j int) { p.order[i], p.order[j] = p.order[j], p.order[i] })
	for i, v := range p.order {
		if v == first {
			p.order[0], p.order[i] = p.order[i], p.order[0]
		}
	}
}

func (p *Player) ToggleShuffle() {
	p.shuffle = !p.shuffle
	if len(p.order) == 0 {
		p.stateChanged()
		return
	}
	cur := p.order[max(p.at, 0)]
	if p.shuffle {
		p.shuffleOrder(cur)
		p.at = 0
	} else {
		for i := range p.order {
			p.order[i] = i
		}
		p.at = cur
	}
	p.stateChanged()
}

func (p *Player) CycleRepeat() {
	p.repeat = (p.repeat + 1) % 3
	p.stateChanged()
}

func (p *Player) Current() *music.Track         { return p.track }
func (p *Player) Queue() []music.Track          { return p.queue }
func (p *Player) Playing() bool                 { return p.playing }
func (p *Player) Loading() bool                 { return p.loading }
func (p *Player) Ready() bool                   { return p.out != nil }
func (p *Player) Err() string                   { return p.err }
func (p *Player) Shuffle() bool                 { return p.shuffle }
func (p *Player) Repeat() RepeatMode            { return p.repeat }
func (p *Player) Lyrics() ([]lyrics.Line, bool) { return p.lyrics, p.lyricsLoaded }
func (p *Player) PlayOrder() ([]int, int)       { return p.order, p.at }
func (p *Player) SeekRev() int                  { return p.posGen }

// UpdateTrack refreshes metadata for a track in the current queue and active playback.
func (p *Player) UpdateTrack(t music.Track) {
	changed := false
	for i := range p.queue {
		if p.queue[i].ID == t.ID {
			p.queue[i] = t
			changed = true
		}
	}
	if p.track != nil && p.track.ID == t.ID {
		updated := t
		p.track = &updated
		p.announce(&updated, nil)
		p.loadCover(p.gen, &updated)
		changed = true
	}
	if changed {
		if p.Changed != nil {
			p.Changed()
		}
		p.stateChanged()
	}
}

func (p *Player) Next() {
	if len(p.order) == 0 {
		return
	}
	at := (p.at + 1) % len(p.order)
	p.loadSkipping(at, 0, forward, true, 0)
}

func (p *Player) Prev() {
	if len(p.order) == 0 {
		return
	}
	if p.out != nil && p.Position() > 3*time.Second {
		p.Seek(0)
		return
	}
	at := p.at - 1
	if at < 0 {
		at = len(p.order) - 1
	}
	p.loadSkipping(at, 0, back, true, 0)
}

func (p *Player) Jump(i int) {
	for k, v := range p.order {
		if v == i {
			p.loadSkipping(k, 0, stay, true, 0)
			return
		}
	}
}

func (p *Player) TogglePlay() {
	if p.out == nil {
		switch {
		case p.loading:
			p.playing = !p.playing
			p.sync()
		case len(p.order) > 0:
			p.loadSkipping(max(p.at, 0), 0, stay, true, p.pending)
		}
		return
	}
	out := p.out
	if p.playing {
		p.playing = false
		p.fade.fade(0, fadeOut, func() {
			p.post(func() {
				if p.out == out && !p.playing {
					out.Pause()
					p.sync()
				}
			})
		})
		p.sync()
		return
	}
	p.playing = true
	p.record()
	if !p.seeking && !out.Playing() {
		if out.Position() >= out.Duration()-time.Second {
			out.Seek(0)
		}
		out.Play()
	}
	p.fade.fade(1, fadeIn, nil)
	p.sync()
}

const seekGap = 30 * time.Millisecond

func (p *Player) Seek(t time.Duration) {
	p.posGen++
	if p.out == nil {
		p.pending = t
		p.stateChanged()
		return
	}
	out := p.out
	if !out.Playing() && !p.seeking {
		out.Seek(t)
		p.sync()
		return
	}
	p.seekGen++
	gen := p.seekGen
	p.seeking, p.seekTo = true, t
	out.Pause()
	time.AfterFunc(seekGap, func() {
		p.post(func() {
			if gen != p.seekGen || p.out != out {
				return
			}
			p.seeking = false
			out.Seek(t)
			if p.playing || !p.fade.silent() {
				out.Play()
			}
			p.sync()
		})
	})
	p.sync()
}

func (p *Player) SetVolume(v float64) {
	p.volume = min(1, max(0, v))
	p.applyGain()
}

func (p *Player) applyGain() {
	g := p.volume * p.volume
	if p.Normalize != nil && p.Normalize() {
		g *= p.gain
	}
	p.fade.setGain(g)
}

const normPreamp = 4

func normGain(st *music.Stream) float64 {
	if st == nil || st.Gain == 0 && st.Peak == 0 {
		return 1
	}
	g := math.Pow(10, (st.Gain+normPreamp)/20)
	if st.Peak > 0 {
		g = min(g, 1/st.Peak)
	}
	return g
}

func (p *Player) Position() time.Duration {
	switch {
	case p.out == nil:
		return p.pending
	case p.seeking:
		return p.seekTo
	}
	return p.out.Position()
}

func (p *Player) Duration() time.Duration {
	switch {
	case p.track == nil:
		return 0
	case p.track.Duration > 0 || p.out == nil:
		return p.track.Length()
	}
	return p.out.Duration()
}

func (p *Player) stop() {
	if out := p.out; out != nil {
		out.Pause()
		time.AfterFunc(100*time.Millisecond, out.Close)
	}
	p.out, p.stream, p.info = nil, nil, nil
	p.seeking = false
	p.fade.attach(nil, 1)
}

const (
	forward = 1
	back    = -1
	stay    = 0
)

func (p *Player) record() {
	if p.track == nil || !p.playing || p.Source == nil {
		return
	}
	if p.track.ID == p.recorded {
		return
	}
	p.recorded = p.track.ID
	t := *p.track
	go p.Source.Played(t)
}

func (p *Player) loadSkipping(at, skipped, dir int, play bool, from time.Duration) {
	t := p.queue[p.order[at]]
	p.stop()
	p.gen++
	gen := p.gen
	p.at = at
	p.track = &t
	p.loading, p.playing, p.err = true, play, ""
	p.lyrics, p.lyricsLoaded = nil, false
	p.pending = from
	p.recorded = ""
	p.announce(&t, nil)
	p.stateChanged()

	p.loadCover(gen, &t)
	p.loadLyrics(gen, t)

	go func() {
		info, out, s, err := p.open(t)
		p.post(func() {
			if gen != p.gen {
				if out != nil {
					out.Close()
				}
				if s != nil {
					s.Close()
				}
				return
			}
			p.loading = false
			if err != nil {
				p.err = "无法播放此音频文件"
				if dir != stay && skipped+1 < len(p.order) {
					next := (at + dir + len(p.order)) % len(p.order)
					p.loadSkipping(next, skipped+1, dir, p.playing, 0)
					return
				}
				p.playing = false
				p.sync()
				return
			}
			p.stream, p.info = s, info
			p.gain = normGain(info)
			p.out = out
			level := 1.0
			if p.pending > 0 {
				level = 0
			}
			p.fade.attach(p.out, level)
			p.applyGain()
			p.out.OnEnd(func() {
				p.post(func() {
					if gen == p.gen {
						p.ended()
					}
				})
			})
			if p.pending > 0 {
				p.out.Seek(p.pending)
				p.pending = 0
			}
			if p.playing {
				p.out.Play()
				p.fade.fade(1, fadeIn, nil)
				p.record()
			}
			p.sync()
		})
	}()
}

func (p *Player) loadCover(gen int, t *music.Track) {
	if t.Album.ImageURL == "" {
		return
	}
	go func() {
		cover, err := music.ReadLocal(t.Album.ImageURL)
		if err == nil {
			p.post(func() {
				if gen == p.gen {
					p.announce(t, cover)
				}
			})
		}
	}()
}

func (p *Player) loadLyrics(gen int, t music.Track) {
	if p.Source == nil {
		return
	}
	go func() {
		var lines []lyrics.Line
		if l, err := p.Source.Lyrics(t.ID); err == nil && l != nil {
			lines = lyrics.FromSource(l)
		}
		p.post(func() {
			if gen == p.gen {
				p.lyrics = lines
				p.lyricsLoaded = true
				p.stateChanged()
			}
		})
	}()
}

func (p *Player) open(t music.Track) (*music.Stream, audioOut, stream, error) {
	if p.Source == nil {
		return nil, nil, nil, music.ErrUnavailable
	}
	info, err := p.Source.Stream(t.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	path, ok := music.PathOf(info.URL)
	if !ok {
		return nil, nil, nil, music.ErrUnavailable
	}
	// Prefer macOS native AVAudioPlayer (CoreAudio/AudioToolbox hardware
	// decoding for MP3, FLAC, M4A, AAC, WAV, ALAC) to avoid pure-Go CPU load.
	if out, err := openNativePlayer(path); err == nil {
		return info, out, nil, nil
	}
	// Fallback to pure-Go decoding (e.g. OGG Vorbis or non-macOS).
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, nil, err
	}
	dl := opened(f, st.Size())
	s, err := openStream(dl, t.Duration)
	if err != nil {
		dl.Close()
		return nil, nil, nil, err
	}
	audio.SetLatency(audio.LatencyPlayback)
	return info, &mygoOut{Player: audio.NewPlayer(s)}, s, nil
}

type Session struct {
	Queue    []music.Track `json:"queue"`
	Order    []int         `json:"order"`
	At       int           `json:"at"`
	Shuffle  bool          `json:"shuffle"`
	Repeat   RepeatMode    `json:"repeat"`
	Position int64         `json:"position"`
}

func (p *Player) Session() (Session, bool) {
	if p.track == nil || p.at < 0 {
		return Session{}, false
	}
	return Session{
		Queue:    p.queue,
		Order:    p.order,
		At:       p.at,
		Shuffle:  p.shuffle,
		Repeat:   p.repeat,
		Position: p.Position().Milliseconds(),
	}, true
}

func (p *Player) Restore(s Session) {
	n := len(s.Queue)
	if n == 0 || len(s.Order) != n || s.At < 0 || s.At >= n {
		return
	}
	seen := make([]bool, n)
	for _, i := range s.Order {
		if i < 0 || i >= n || seen[i] {
			return
		}
		seen[i] = true
	}
	p.queue, p.order = s.Queue, s.Order
	p.shuffle, p.repeat = s.Shuffle, s.Repeat%3
	p.loadSkipping(s.At, 0, stay, false, time.Duration(s.Position)*time.Millisecond)
}
