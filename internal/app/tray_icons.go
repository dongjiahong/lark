package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"
)

var (
	trayCtrlIconsOnce   sync.Once
	trayGroupPlayBytes  []byte
	trayGroupPauseBytes []byte
)

func initTrayCtrlIcons() {
	trayCtrlIconsOnce.Do(func() {
		// Single 144×36 (72×18 pt @2x) grouped control strip:
		// Left third  [0..48)  : Previous (⏮)
		// Middle third [48..96): Play / Pause (▶ / ⏸)
		// Right third [96..144): Next (⏭)
		prevSDF := func(x, y float64) float64 {
			bar := sdRoundBox(x, y, 16.5, 18.0, 1.6, 7.2, 1.0)
			tri := sdTriangle(x, y, 31.5, 12.2, 20.4, 18.0, 31.5, 23.8) - 1.1
			return min(bar, tri)
		}
		nextSDF := func(x, y float64) float64 {
			tri := sdTriangle(x, y, 112.5, 12.2, 123.6, 18.0, 112.5, 23.8) - 1.1
			bar := sdRoundBox(x, y, 127.5, 18.0, 1.6, 7.2, 1.0)
			return min(tri, bar)
		}
		playSDF := func(x, y float64) float64 {
			return sdTriangle(x, y, 66.2, 10.6, 79.2, 18.0, 66.2, 25.4) - 1.4
		}
		pauseSDF := func(x, y float64) float64 {
			left := sdRoundBox(x, y, 67.5, 18.0, 2.4, 7.8, 1.3)
			right := sdRoundBox(x, y, 76.5, 18.0, 2.4, 7.8, 1.3)
			return min(left, right)
		}

		trayGroupPlayBytes = renderTrayStripPNG(144, 36, func(x, y float64) float64 {
			return min(prevSDF(x, y), min(playSDF(x, y), nextSDF(x, y)))
		})
		trayGroupPauseBytes = renderTrayStripPNG(144, 36, func(x, y float64) float64 {
			return min(prevSDF(x, y), min(pauseSDF(x, y), nextSDF(x, y)))
		})
	})
}

func trayCtrlGroupPlayPNG() []byte {
	initTrayCtrlIcons()
	return trayGroupPlayBytes
}

func trayCtrlGroupPausePNG() []byte {
	initTrayCtrlIcons()
	return trayGroupPauseBytes
}

// renderTrayStripPNG rasterizes a w×h black-on-transparent PNG suitable for
// macOS template menu bar icons using a signed distance field.
func renderTrayStripPNG(w, h int, sdf func(x, y float64) float64) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		py := float64(y) + 0.5
		for x := range w {
			px := float64(x) + 0.5
			d := sdf(px, py)
			alpha := clamp01(0.5 - d)
			if alpha > 0 {
				img.SetNRGBA(x, y, color.NRGBA{
					R: 0,
					G: 0,
					B: 0,
					A: uint8(math.Round(alpha * 255)),
				})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func sdRoundBox(px, py, cx, cy, hx, hy, r float64) float64 {
	qx := math.Abs(px-cx) - (hx - r)
	qy := math.Abs(py-cy) - (hy - r)
	return math.Hypot(max(qx, 0), max(qy, 0)) + min(max(qx, qy), 0) - r
}

func sdTriangle(px, py, ax, ay, bx, by, cx, cy float64) float64 {
	e0x, e0y := bx-ax, by-ay
	e1x, e1y := cx-bx, cy-by
	e2x, e2y := ax-cx, ay-cy

	v0x, v0y := px-ax, py-ay
	v1x, v1y := px-bx, py-by
	v2x, v2y := px-cx, py-cy

	t0 := clamp01((v0x*e0x + v0y*e0y) / (e0x*e0x + e0y*e0y))
	t1 := clamp01((v1x*e1x + v1y*e1y) / (e1x*e1x + e1y*e1y))
	t2 := clamp01((v2x*e2x + v2y*e2y) / (e2x*e2x + e2y*e2y))

	pq0x, pq0y := v0x-e0x*t0, v0y-e0y*t0
	pq1x, pq1y := v1x-e1x*t1, v1y-e1y*t1
	pq2x, pq2y := v2x-e2x*t2, v2y-e2y*t2

	s := 1.0
	if e0x*e2y-e0y*e2x < 0 {
		s = -1.0
	}
	d0 := pq0x*pq0x + pq0y*pq0y
	d1 := pq1x*pq1x + pq1y*pq1y
	d2 := pq2x*pq2x + pq2y*pq2y
	c0 := s * (v0x*e0y - v0y*e0x)
	c1 := s * (v1x*e1y - v1y*e1x)
	c2 := s * (v2x*e2y - v2y*e2x)

	dist := math.Sqrt(min(d0, min(d1, d2)))
	if min(c0, min(c1, c2)) > 0 {
		return -dist
	}
	return dist
}
