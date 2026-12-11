package player

import (
	"cmp"
	"encoding/binary"
	"io"
	"os"
	"sync"

	"github.com/egoist/mygo/audio"
	gomp3 "github.com/hajimehoshi/go-mp3"
)

// download wraps a local audio file on disk for the decoders.
type download struct {
	mu     sync.Mutex
	file   *os.File
	n      int64
	size   int64
	done   bool
	err    error
	users  int
	closed bool
	onDisk bool
}

func opened(f *os.File, size int64) *download {
	return &download{file: f, n: size, size: size, done: true, users: 1, onDisk: true}
}

func (d *download) Close() {
	d.mu.Lock()
	closed := d.closed
	d.closed = true
	d.mu.Unlock()
	if !closed {
		d.release()
	}
}

func (d *download) release() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.users--; d.users > 0 {
		return
	}
	if d.file != nil {
		d.file.Close()
		d.file = nil
	}
	d.n = 0
}

func (d *download) waitFor(n int64) int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.n
}

func (d *download) readAt(b []byte, off int64) (int, error) {
	n := min(int64(len(b)), d.n-off)
	if n <= 0 || d.file == nil {
		return 0, nil
	}
	return d.file.ReadAt(b[:n], off)
}

func (d *download) peek(off int64, n int) []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	b := make([]byte, n)
	got, _ := d.readAt(b, off)
	return b[:got]
}

type window struct {
	dl  *download
	off int64
	b   []byte
}

func (w *window) at(off int64, n int) []byte {
	if off < w.off || off+int64(n) > w.off+int64(len(w.b)) {
		w.off, w.b = off, w.dl.peek(off, max(n, 32<<10))
	}
	return w.b[off-w.off : min(int64(len(w.b)), off-w.off+int64(n))]
}

type downloadReader struct {
	d   *download
	pos int64
}

func (r *downloadReader) Read(p []byte) (int, error) {
	d := r.d
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.n <= r.pos {
		if d.err != nil {
			return 0, d.err
		}
		return 0, io.EOF
	}
	n, err := d.readAt(p, r.pos)
	if n == 0 {
		return 0, cmp.Or(err, io.ErrUnexpectedEOF)
	}
	r.pos += int64(n)
	return n, nil
}

// spectrum is a zero-cost stub so decoders do no FFT work in Lark.
type spectrum struct{}

func newSpectrum(int) *spectrum           { return nil }
func (*spectrum) feed(int64, []float32)   {}

type stream interface {
	audio.Decoder
	Close() error
	source() (*download, *spectrum)
}

func openStream(dl *download, durationMs int64) (stream, error) {
	if head := dl.peek(0, 12); len(head) == 12 {
		switch {
		case string(head[4:8]) == "ftyp":
			return openMP4Stream(dl)
		case (string(head[:4]) == "RIFF" || string(head[:4]) == "RF64") && string(head[8:12]) == "WAVE":
			return openWAVStream(dl)
		}
	}
	off := id3Size(dl)
	if dl.waitFor(off+7) >= off+4 {
		head := dl.peek(off, 7)
		switch string(head[:4]) {
		case "fLaC":
			return openFLACStream(dl)
		case "OggS":
			return openOggStream(dl, durationMs)
		}
		if _, _, ok := adtsHeader(head); ok {
			return openADTSStream(dl, off, durationMs)
		}
	}
	return openMP3Stream(dl, durationMs)
}

type mp3Stream struct {
	dl       *download
	dec      *gomp3.Decoder
	rate     int
	frames   int64
	start    int64
	pos      int64
	skip     int
	buf      []byte
	spec     *spectrum
	drop     func()
	closeMu  sync.Once
	starts   []int64
	perFrame int64
}

func openMP3Stream(dl *download, durationMs int64) (*mp3Stream, error) {
	s := &mp3Stream{dl: dl, drop: dl.Close}
	dec, err := gomp3.NewDecoder(&downloadReader{d: dl})
	if err != nil {
		return nil, err
	}
	s.dec, s.rate = dec, dec.SampleRate()
	s.frames = durationMs * int64(s.rate) / 1000
	s.start = id3Size(dl)
	if s.frames <= 0 {
		s.frames = s.estimateFrames()
	}
	return s, nil
}

func id3Size(dl *download) int64 {
	b := dl.peek(0, 10)
	if len(b) < 10 || string(b[:3]) != "ID3" {
		return 0
	}
	size := int64(b[6]&0x7f)<<21 | int64(b[7]&0x7f)<<14 | int64(b[8]&0x7f)<<7 | int64(b[9]&0x7f)
	return 10 + size
}

func (s *mp3Stream) SampleRate() int { return s.rate }
func (s *mp3Stream) Channels() int   { return 2 }
func (s *mp3Stream) Len() int64      { return s.frames }

func (s *mp3Stream) Read(dst []float32) (int, error) {
	n := len(dst) / 2 * 4
	if cap(s.buf) < n {
		s.buf = make([]byte, n)
	}
	b := s.buf[:n]
	for s.skip > 0 {
		got, err := io.ReadFull(s.dec, b[:min(n, s.skip)])
		s.skip -= got
		if err != nil {
			s.skip = 0
		}
	}
	got, err := io.ReadFull(s.dec, b)
	got -= got % 4
	samples := got / 2
	for i := range samples {
		dst[i] = float32(int16(binary.LittleEndian.Uint16(b[2*i:]))) / (1 << 15)
	}
	s.pos += int64(samples / 2)
	if samples > 0 {
		return samples, nil
	}
	if err == io.ErrUnexpectedEOF || err == nil {
		err = io.EOF
	}
	return 0, err
}

const preroll = 4 * 1152

func (s *mp3Stream) SetPosition(frame int64) error {
	if s.starts == nil {
		s.indexFrames()
	}
	var off, at int64
	if from := frame - preroll; from > 0 && len(s.starts) > 0 {
		i := min(from/s.perFrame, int64(len(s.starts)-1))
		off, at = s.starts[i], i*s.perFrame
	}
	dec, err := gomp3.NewDecoder(&downloadReader{d: s.dl, pos: off})
	if err != nil {
		return err
	}
	s.dec, s.pos = dec, frame
	s.skip = int(frame-at) * 4
	return nil
}

func (s *mp3Stream) indexFrames() {
	w := window{dl: s.dl}
	s.starts, s.perFrame = []int64{}, 1152
	off := findFrame(s.dl, s.start)
	for {
		b := w.at(off, 4)
		size := frameSize(b)
		if size == 0 {
			break
		}
		if len(s.starts) == 0 && b[1]>>3&3 != 3 {
			s.perFrame = 576
		}
		s.starts = append(s.starts, off)
		off += int64(size)
	}
	if n := int64(len(s.starts)) * s.perFrame; n > 0 {
		s.frames = n
	}
}

func (s *mp3Stream) estimateFrames() int64 {
	size := s.dl.size
	if size <= 0 {
		return 0
	}
	b := s.dl.peek(s.start, 4)
	n := frameSize(b)
	if n == 0 {
		return 0
	}
	perFrame := int64(1152)
	if b[1]>>3&3 != 3 {
		perFrame = 576
	}
	return (size - s.start) / int64(n) * perFrame
}

func (s *mp3Stream) source() (*download, *spectrum) { return s.dl, s.spec }

func (s *mp3Stream) Close() error {
	s.closeMu.Do(s.drop)
	return nil
}

func findFrame(dl *download, off int64) int64 {
	w := window{dl: dl}
	for tries := 0; tries < 64<<10; tries++ {
		if dl.n < off+4 {
			return off
		}
		size := frameSize(w.at(off, 4))
		if size > 0 {
			next := w.at(off+int64(size), 4)
			if len(next) < 4 || frameSize(next) > 0 {
				return off
			}
		}
		off++
	}
	return off
}

var (
	bitratesV1 = [16]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 0}
	bitratesV2 = [16]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160, 0}
	rates      = [4]int{44100, 48000, 32000, 0}
)

func frameSize(b []byte) int {
	if len(b) < 4 || b[0] != 0xff || b[1]&0xe0 != 0xe0 {
		return 0
	}
	version := (b[1] >> 3) & 3
	layer := (b[1] >> 1) & 3
	if version == 1 || layer != 1 {
		return 0
	}
	bi, ri := b[2]>>4, (b[2]>>2)&3
	if bi == 0 || bi == 15 || ri == 3 {
		return 0
	}
	pad := int(b[2]>>1) & 1
	rate := rates[ri]
	switch version {
	case 3:
		return 144*bitratesV1[bi]*1000/rate + pad
	case 2:
		return 72*bitratesV2[bi]*1000/(rate/2) + pad
	default:
		return 72*bitratesV2[bi]*1000/(rate/4) + pad
	}
}
