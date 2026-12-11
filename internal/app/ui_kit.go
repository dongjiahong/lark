package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lark/internal/player"
)

type palette struct {
	dark      bool
	bg        style.Color
	sidebar   style.Color
	panel     style.Color
	surface   style.Color
	text      style.Color
	muted     style.Color
	faint     style.Color
	hairline  style.Color
	hover     style.Color
	press     style.Color
	trackBg   style.Color
	volFill   style.Color
	accent    style.Color
	onAccent  style.Color
	heart     style.Color
	cardShade style.Color
	subtle    style.Color
}

var lightPalette = palette{
	bg:        style.Hex("#fafbfd"),
	sidebar:   style.Hex("#f1f4f8"),
	panel:     style.Hex("#f7f9fc"),
	surface:   style.Hex("#ffffff"),
	text:      style.Hex("#141c2b"),
	muted:     style.RGBA(20, 28, 43, 0.56),
	faint:     style.RGBA(20, 28, 43, 0.34),
	hairline:  style.RGBA(20, 28, 43, 0.08),
	hover:     style.RGBA(20, 28, 43, 0.045),
	press:     style.RGBA(20, 28, 43, 0.085),
	trackBg:   style.RGBA(20, 28, 43, 0.09),
	volFill:   style.RGBA(20, 28, 43, 0.38),
	accent:    style.Hex("#d96b34"),
	onAccent:  style.Hex("#ffffff"),
	heart:     style.Hex("#e05260"),
	cardShade: style.RGBA(12, 20, 36, 0.14),
	subtle:    style.RGBA(20, 28, 43, 0.045).Over(style.Hex("#fafbfd")),
}

var darkPalette = palette{
	dark:      true,
	bg:        style.Hex("#111622"),
	sidebar:   style.Hex("#151c2b"),
	panel:     style.Hex("#182030"),
	surface:   style.Hex("#1f2a3e"),
	text:      style.Hex("#f4f6fa"),
	muted:     style.RGBA(244, 246, 250, 0.58),
	faint:     style.RGBA(244, 246, 250, 0.34),
	hairline:  style.RGBA(244, 246, 250, 0.085),
	hover:     style.RGBA(244, 246, 250, 0.065),
	press:     style.RGBA(244, 246, 250, 0.12),
	trackBg:   style.RGBA(244, 246, 250, 0.12),
	volFill:   style.RGBA(244, 246, 250, 0.44),
	accent:    style.Hex("#ff9e5e"),
	onAccent:  style.Hex("#111622"),
	heart:     style.Hex("#f06c79"),
	cardShade: style.RGBA(0, 0, 0, 0.48),
	subtle:    style.RGBA(255, 255, 255, 0.06).Over(style.Hex("#111622")),
}

var appPalette = palette{
	bg:        style.LightDark(lightPalette.bg, darkPalette.bg),
	sidebar:   style.LightDark(lightPalette.sidebar, darkPalette.sidebar),
	panel:     style.LightDark(lightPalette.panel, darkPalette.panel),
	surface:   style.LightDark(lightPalette.surface, darkPalette.surface),
	text:      style.LightDark(lightPalette.text, darkPalette.text),
	muted:     style.LightDark(lightPalette.muted, darkPalette.muted),
	faint:     style.LightDark(lightPalette.faint, darkPalette.faint),
	hairline:  style.LightDark(lightPalette.hairline, darkPalette.hairline),
	hover:     style.LightDark(lightPalette.hover, darkPalette.hover),
	press:     style.LightDark(lightPalette.press, darkPalette.press),
	trackBg:   style.LightDark(lightPalette.trackBg, darkPalette.trackBg),
	volFill:   style.LightDark(lightPalette.volFill, darkPalette.volFill),
	accent:    style.LightDark(lightPalette.accent, darkPalette.accent),
	onAccent:  style.LightDark(lightPalette.onAccent, darkPalette.onAccent),
	heart:     style.LightDark(lightPalette.heart, darkPalette.heart),
	cardShade: style.LightDark(lightPalette.cardShade, darkPalette.cardShade),
	subtle:    style.LightDark(lightPalette.subtle, darkPalette.subtle),
}

func useAccent(t *ui.Theme, p palette) {
	black, white := style.Hex("#000000"), style.Hex("#ffffff")
	t.Accent, t.AccentText = p.accent, p.onAccent
	t.AccentHover, t.AccentPressed = p.accent.MixOklab(black, 0.1), p.accent.MixOklab(black, 0.2)
	if p.dark {
		t.AccentHover, t.AccentPressed = p.accent.MixOklab(white, 0.14), p.accent.MixOklab(black, 0.14)
	}
}

func appThemes() (light, dark *ui.Theme) {
	light = ui.LightTheme()
	useAccent(light, lightPalette)
	light.Selection = lightPalette.accent.Alpha(0.28)
	dark = ui.DarkTheme()
	useAccent(dark, darkPalette)
	dark.Selection = darkPalette.accent.Alpha(0.28)
	return light, dark
}

func iconButton(icon *ui.SVG, size float32, color style.Color, label string) ui.Element {
	b := ui.ButtonBase().Style(
		style.Width(size+14), style.Height(size+14),
		style.Align(style.Center), style.Justify(style.Center),
		style.Radius(999),
		style.TextColor(color),
		style.Background(style.Transparent),
		style.Hover(style.Background(style.RGBA(128, 128, 128, 0.13))),
		style.Pressed(style.Scale(0.90)),
	).FocusRing(false).Label(label)
	b.Children(func() { ui.Icon(icon).Style(style.Width(size), style.Height(size)) })
	return b
}

func iconButtonDyn(icon func() *ui.SVG, size float32, color func() style.Color, label func() string) ui.Element {
	b := ui.ButtonBase().Style(
		style.Width(size+14), style.Height(size+14),
		style.Align(style.Center), style.Justify(style.Center),
		style.Radius(999),
		style.TextColor(color),
		style.Background(style.Transparent),
		style.Hover(style.Background(style.RGBA(128, 128, 128, 0.13))),
		style.Pressed(style.Scale(0.90)),
	).FocusRing(false).Label(label)
	b.Children(func() { ui.Icon(icon).Style(style.Width(size), style.Height(size)) })
	return b
}

func pillButton(icon *ui.SVG, label string, bg, fg style.Color) ui.Element {
	b := ui.ButtonBase().Style(
		style.Height(30), style.Padding(0, 13, 0, 13), style.Gap(6),
		style.Radius(999), style.Align(style.Center),
		style.TextColor(fg), style.Background(bg),
		style.Hover(style.Opacity(0.9)),
		style.Pressed(style.Scale(0.96)),
	).FocusRing(false).Label(label)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(style.Width(13), style.Height(13))
		}
		ui.Text(label).Style(style.FontSize(12.5), style.FontWeight(600), style.SingleLine(true))
	})
	return b
}

func (a *app) cover(url string, px int, size, radius float32) ui.Element {
	p := a.pal
	box := ui.Box().Style(
		style.Width(size), style.Height(size),
		style.Radius(radius), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center),
		style.Background(p.subtle),
		style.BorderWidth(1), style.BorderColor(p.hairline),
	)
	if url == "" {
		box.Children(func() {
			ui.Icon(iconNote).Style(style.Width(size*0.36), style.Height(size*0.36), style.TextColor(p.faint))
		})
		return box
	}
	key := sized(url, px)
	if art := a.art.get(key); art != nil {
		if art.bmp != nil {
			box.Children(func() {
				ui.Image(art.bmp).Fit(ui.Cover).Style(
					style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
					style.Radius(radius),
				)
			})
			return box
		}
		box.Children(func() {
			ui.Icon(iconNote).Style(style.Width(size*0.36), style.Height(size*0.36), style.TextColor(p.faint))
		})
		return box
	}
	bmp := ui.NewMemo(func() *ui.Bitmap {
		if art := a.art.watch(key); art != nil {
			return art.bmp
		}
		return nil
	})
	box.Children(func() {
		ui.Show(func() bool { return bmp.Get() == nil }, func() {
			ui.Icon(iconNote).Style(style.Width(size*0.36), style.Height(size*0.36), style.TextColor(p.faint))
		})
		ui.Show(func() bool { return bmp.Get() != nil }, func() {
			ui.Image(func() ui.ImageSource { return bmp.Get() }).Fit(ui.Cover).Style(
				style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
				style.Radius(radius),
			)
		})
	})
	return box
}

// clock formats playback durations cleanly without wrapping, switching to
// H:MM:SS for long tracks (e.g. 3-hour rain / white-noise files).
func clock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Round(time.Second) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, (s%3600)/60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func secs(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

type scrubState struct {
	v      *ui.Signal[float64]
	held   *ui.Signal[bool]
	active bool
}

func (st *scrubState) init() {
	if st.v == nil {
		st.v = ui.NewSignal(0.0)
	}
	if st.held == nil {
		st.held = ui.NewSignal(false)
	}
}

// scrubber is a sleek, zero-timer progress slider that stays ultra-thin at
// rest and reveals a tactile thumb on hover or drag.
func (a *app) scrubber(st *scrubState, track, fill style.Color, height float32) ui.Element {
	st.init()
	pl := a.pl
	hovered := ui.NewSignal(false)

	durFn := func() float64 {
		a.ps.dur.Get()
		return max(pl.Duration().Seconds(), 1)
	}

	ui.Watch(func() time.Duration {
		return a.ps.pos.Get()
	}, func(pos, _ time.Duration) {
		if !st.active && !st.held.Peek() {
			st.v.Set(pos.Seconds())
		}
	})

	s := ui.SliderBase(st.v, 0, durFn).Style(style.Height(height), style.Cursor(style.CursorPointer)).FocusRing(false).Label("播放进度")
	s.OnHover(func(in bool) { hovered.Set(in) })
	s.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				st.held.Set(true)
				st.active = true
			}
		case ui.PointerRelease, ui.PointerCancel:
			if st.held.Peek() {
				st.held.Set(false)
			}
			if st.active {
				st.active = false
				dur := pl.Duration().Seconds()
				pl.Seek(secs(min(st.v.Peek(), max(0, dur-0.5))))
			}
		}
	})
	s.OnChange(func() {
		if !st.active && !st.held.Peek() {
			dur := pl.Duration().Seconds()
			pl.Seek(secs(min(st.v.Peek(), max(0, dur-0.5))))
		}
		s.Repaint()
	})

	ui.Effect(func() {
		hovered.Get()
		st.held.Get()
		st.v.Get()
		a.ps.seekRev.Get()
		a.ps.dur.Get()
		a.ps.playing.Get()
		s.Repaint()
	})

	s.Draw(func(p *ui.Painter, r ui.Rect) {
		dur := pl.Duration().Seconds()
		at := st.v.Peek()
		if !st.active {
			at = pl.Position().Seconds()
		}
		frac := float32(0)
		if dur > 0 {
			frac = float32(min(1, max(0, at/dur)))
		}
		hot := hovered.Peek() || st.held.Peek()
		th := float32(3)
		if hot {
			th = 4.5
		}
		trColor := p.Theme().Resolve(track)
		flColor := p.Theme().Resolve(fill)
		y := r.Y + (r.H-th)/2
		head := r.X + r.W*frac
		p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: th}, trColor, th/2)
		if head > r.X+0.5 {
			p.Fill(ui.Rect{X: r.X, Y: y, W: max(th, head-r.X), H: th}, flColor, th/2)
		}
		if hot {
			const k = float32(10)
			p.Fill(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, flColor, k/2)
		}
	})
	return s
}

// transport renders tactile playback controls anchored by a circular primary
// Play/Pause button (inspired by Apple Music MiniPlayer & Dieter Rams hardware).
func (a *app) transport(primarySize float32) {
	p := a.pal
	pl := a.pl
	secBtn := primarySize * 0.84
	auxBtn := primarySize * 0.74
	secIcon := primarySize * 0.41
	auxIcon := primarySize * 0.36

	ui.Row().Style(style.Gap(primarySize*0.28), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		// Shuffle
		shuf := ui.ButtonBase().Key("shuffle").Style(
			style.Width(auxBtn), style.Height(auxBtn), style.Radius(999),
			style.Align(style.Center), style.Justify(style.Center),
			style.Background(func() style.Color {
				if a.ps.shuffle.Get() {
					return p.accent.Alpha(0.13)
				}
				return style.Transparent
			}),
			style.Hover(style.Background(p.hover)),
			style.Pressed(style.Scale(0.90)),
		).FocusRing(false).Label("随机播放")
		shuf.Children(func() {
			ui.Icon(iconShuffle).Style(
				style.Width(auxIcon), style.Height(auxIcon),
				style.TextColor(func() style.Color {
					if a.ps.shuffle.Get() {
						return p.accent
					}
					return p.faint
				}),
			)
		})
		shuf.OnClick(func() { pl.ToggleShuffle() })

		// Prev
		prev := ui.ButtonBase().Key("prev").Style(
			style.Width(secBtn), style.Height(secBtn), style.Radius(999),
			style.Align(style.Center), style.Justify(style.Center),
			style.TextColor(p.text),
			style.Hover(style.Background(p.hover)),
			style.Pressed(style.Scale(0.90)),
		).FocusRing(false).Label("上一首")
		prev.Children(func() { ui.Icon(iconPrev).Style(style.Width(secIcon), style.Height(secIcon)) })
		prev.OnClick(func() { pl.Prev() })

		// Primary tactile circular Play/Pause button
		playBtn := ui.ButtonBase().Key("play").Style(
			style.Width(primarySize), style.Height(primarySize), style.Radius(999),
			style.Align(style.Center), style.Justify(style.Center),
			style.Background(p.text),
			style.TextColor(p.bg),
			style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: -2, Color: p.cardShade}),
			style.Hover(style.Opacity(0.88)),
			style.Pressed(style.Scale(0.92)),
		).FocusRing(false).Label("播放/暂停")
		playBtn.Children(func() {
			ui.Icon(func() *ui.SVG {
				if a.ps.playing.Get() {
					return iconPause
				}
				return iconPlay
			}).Style(
				style.Width(primarySize*0.42), style.Height(primarySize*0.42),
				style.Dynamic(func() style.Attr {
					if !a.ps.playing.Get() {
						return style.Margin(0, 0, 0, 1.2)
					}
					return style.Attr{}
				}),
			)
		})
		playBtn.OnClick(func() { pl.TogglePlay() })

		// Next
		next := ui.ButtonBase().Key("next").Style(
			style.Width(secBtn), style.Height(secBtn), style.Radius(999),
			style.Align(style.Center), style.Justify(style.Center),
			style.TextColor(p.text),
			style.Hover(style.Background(p.hover)),
			style.Pressed(style.Scale(0.90)),
		).FocusRing(false).Label("下一首")
		next.Children(func() { ui.Icon(iconNext).Style(style.Width(secIcon), style.Height(secIcon)) })
		next.OnClick(func() { pl.Next() })

		// Repeat
		rep := ui.ButtonBase().Key("repeat").Style(
			style.Width(auxBtn), style.Height(auxBtn), style.Radius(999),
			style.Align(style.Center), style.Justify(style.Center),
			style.Background(func() style.Color {
				if a.ps.repeat.Get() != player.RepeatOff {
					return p.accent.Alpha(0.13)
				}
				return style.Transparent
			}),
			style.Hover(style.Background(p.hover)),
			style.Pressed(style.Scale(0.90)),
		).FocusRing(false).Label("循环模式")
		rep.Children(func() {
			ui.Icon(func() *ui.SVG {
				if a.ps.repeat.Get() == player.RepeatOne {
					return iconRepeat1
				}
				return iconRepeat
			}).Style(
				style.Width(auxIcon), style.Height(auxIcon),
				style.TextColor(func() style.Color {
					if a.ps.repeat.Get() != player.RepeatOff {
						return p.accent
					}
					return p.faint
				}),
			)
		})
		rep.OnClick(func() { pl.CycleRepeat() })
	})
}

func volumeIcon(v float64) *ui.SVG {
	switch {
	case v == 0:
		return iconMute
	case v < 0.45:
		return iconVolumeLow
	default:
		return iconVolume
	}
}

// volumeControl renders a quiet, low-contrast neutral slider that stays
// visually subordinate to playback controls and reveals a thumb on hover.
func (a *app) volumeControl(width float32) {
	p := a.pal
	hovered := ui.NewSignal(false)

	ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		muteBtn := ui.ButtonBase().Key("mute").Style(
			style.Width(24), style.Height(24), style.Radius(999),
			style.Align(style.Center), style.Justify(style.Center),
			style.TextColor(p.faint),
			style.Hover(style.Background(p.hover)),
			style.Pressed(style.Scale(0.90)),
		).FocusRing(false).Label("静音")
		muteBtn.Children(func() {
			ui.Icon(func() *ui.SVG { return volumeIcon(a.volume.Get()) }).Style(style.Width(13.5), style.Height(13.5))
		})
		muteBtn.OnClick(func() {
			v := a.volume.Peek()
			if v > 0 {
				a.mutedFrom = v
				v = 0
			} else {
				v = max(a.mutedFrom, 0.5)
			}
			a.volume.Set(v)
			a.pl.SetVolume(v)
		})

		s := ui.SliderBase(a.volume, 0, 1).Key("vol").Style(style.Width(width), style.Height(16), style.Cursor(style.CursorPointer)).FocusRing(false).Label("音量")
		s.OnHover(func(in bool) { hovered.Set(in) })
		s.OnChange(func() { a.pl.SetVolume(a.volume.Peek()) })
		ui.Effect(func() {
			a.volume.Get()
			hovered.Get()
			s.Repaint()
		})
		s.Draw(func(pt *ui.Painter, r ui.Rect) {
			hot := hovered.Peek()
			th := float32(3)
			if hot {
				th = 4
			}
			v := float32(a.volume.Peek())
			y := r.Y + (r.H-th)/2
			head := r.X + r.W*v
			fl := pt.Theme().Resolve(p.volFill)
			if hot {
				fl = pt.Theme().Resolve(p.muted)
			}
			pt.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: th}, pt.Theme().Resolve(p.trackBg), th/2)
			if head > r.X+0.5 {
				pt.Fill(ui.Rect{X: r.X, Y: y, W: max(th, head-r.X), H: th}, fl, th/2)
			}
			if hot {
				const k = float32(9)
				pt.Fill(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, fl, k/2)
			}
		})
	})
}
