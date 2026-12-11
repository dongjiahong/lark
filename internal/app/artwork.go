package app

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"lark/internal/music"
)

type artwork struct {
	bmp    *ui.Bitmap
	failed bool
	used   time.Time
	size   int
}

// artCache decodes local cover images on background goroutines with a tight
// 16 MB compressed-byte LRU cap and releases decoded CPU pixels after upload.
type artCache struct {
	art   map[string]*artwork
	sigs  map[string]*ui.Signal[*artwork]
	busy  map[string]bool
	sem   chan struct{}
	post  func(func())
	size  int
	limit int
}

const artLimit = 16 << 20

func newArtCache(post func(func())) *artCache {
	return &artCache{
		art:   map[string]*artwork{},
		sigs:  map[string]*ui.Signal[*artwork]{},
		busy:  map[string]bool{},
		sem:   make(chan struct{}, 3),
		post:  post,
		limit: artLimit,
	}
}

func sized(url string, px int) string {
	if url == "" {
		return ""
	}
	return fmt.Sprintf("%s#%d", url, px)
}

func splitSized(key string) (string, int) {
	i := strings.LastIndexByte(key, '#')
	if i < 0 {
		return key, 0
	}
	px, err := strconv.Atoi(key[i+1:])
	if err != nil {
		return key, 0
	}
	return key[:i], px
}

func (c *artCache) watch(key string) *artwork {
	if key == "" {
		return nil
	}
	if a := c.get(key); a != nil {
		return a
	}
	sig := c.sigs[key]
	if sig == nil {
		sig = ui.NewSignal[*artwork](nil)
		c.sigs[key] = sig
	}
	return sig.Get()
}

func (c *artCache) get(key string) *artwork {
	if key == "" {
		return nil
	}
	if a, ok := c.art[key]; ok {
		a.used = time.Now()
		return a
	}
	if c.busy[key] {
		return nil
	}
	c.busy[key] = true
	go func() {
		c.sem <- struct{}{}
		url, px := splitSized(key)
		b, err := music.ReadLocal(url)
		var bmp *ui.Bitmap
		var sz int
		if err == nil {
			bmp, sz, err = decodeCover(b, px)
		}
		<-c.sem
		c.post(func() {
			delete(c.busy, key)
			if err != nil || bmp == nil {
				c.add(key, &artwork{failed: true, used: time.Now()})
				return
			}
			c.add(key, &artwork{bmp: bmp, used: time.Now(), size: sz})
			time.AfterFunc(500*time.Millisecond, func() { mygo.RunOnMain(bmp.ReleasePixels) })
		})
	}()
	return nil
}

func (c *artCache) add(key string, a *artwork) {
	c.art[key] = a
	c.size += a.size
	if sig := c.sigs[key]; sig != nil {
		sig.Set(a)
		delete(c.sigs, key)
	}
	if c.size <= c.limit {
		return
	}
	keys := make([]string, 0, len(c.art))
	for k := range c.art {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(x, y string) int { return c.art[x].used.Compare(c.art[y].used) })
	for _, k := range keys {
		if c.size <= c.limit*3/4 {
			break
		}
		c.size -= c.art[k].size
		delete(c.art, k)
	}
}

func decodeCover(b []byte, px int) (*ui.Bitmap, int, error) {
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, 0, err
	}
	if size := img.Bounds().Size(); px > 0 && max(size.X, size.Y) > px*3/2 {
		w, h := px, size.Y*px/size.X
		if size.Y > size.X {
			w, h = size.X*px/size.Y, px
		}
		small := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
		draw.ApproxBiLinear.Scale(small, small.Bounds(), img, img.Bounds(), draw.Over, nil)
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, small, &jpeg.Options{Quality: 88}); err == nil {
			bmp, err := ui.DecodeBitmap(buf.Bytes())
			if err == nil {
				return bmp, buf.Len(), nil
			}
		}
	}
	bmp, err := ui.DecodeBitmap(b)
	if err != nil {
		return nil, 0, err
	}
	return bmp, len(b), nil
}
