package app

import (
	_ "embed"
	"fmt"
	"log"
	"runtime"
	"runtime/debug"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lark/internal/music"
	"lark/internal/player"
)

//go:embed tray/tray-template.png
var trayTemplate []byte

//go:embed tray/tray.png
var trayColor []byte

const (
	popPanelNone   = 0
	popPanelVolume = 1
	popPanelLyrics = 2
	popPanelQueue  = 3

	popW          = 316
	popHCollapsed = 132
	popHVolume    = 168
	popHLyrics    = 352
	popHQueue     = 392
)

func (a *app) popoverHeight() float64 {
	switch a.popPanel.Peek() {
	case popPanelVolume:
		return popHVolume
	case popPanelLyrics:
		return popHLyrics
	case popPanelQueue:
		return popHQueue
	default:
		return popHCollapsed
	}
}

func (a *app) syncPopoverSize(animate bool) {
	if a.popWin == nil {
		return
	}
	resizePopoverPreservingTop(a.popWin.NativeHandle(), popW, a.popoverHeight(), animate)
}

func (a *app) togglePopPanel(panel int) {
	if a.popPanel.Peek() == panel {
		a.popPanel.Set(popPanelNone)
	} else {
		a.popPanel.Set(panel)
	}
	a.syncPopoverSize(true)
}

func (a *app) initTray() {
	icon, template := trayColor, false
	if runtime.GOOS == "darwin" {
		icon, template = trayTemplate, true
	}
	t, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "lark-tray",
		Icon:           icon,
		IconIsTemplate: template,
		ToolTip:        "Lark",
		Menu:           a.trayMenu(),
	})
	if err != nil {
		log.Println("tray:", err)
		return
	}
	t.OnClick(a.togglePopover)
	a.tray = t
	a.syncMenuBarControls()
}

func (a *app) syncMenuBarControls() {
	if !a.settings.MenuBarControls {
		a.destroyMenuBarControls()
		return
	}
	if a.trayCtrl != nil {
		a.updateMenuBarControlsState()
		return
	}
	template := runtime.GOOS == "darwin"

	icon := trayCtrlGroupPlayPNG()
	tip := "上一首 / 播放 / 下一首"
	if a.pl != nil && a.pl.Playing() {
		icon = trayCtrlGroupPausePNG()
		tip = "上一首 / 暂停 / 下一首"
	}

	ctrlTray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "lark-ctrl-group",
		Icon:           icon,
		IconIsTemplate: template,
		ToolTip:        tip,
	})
	if err != nil {
		log.Println("tray controls:", err)
		return
	}

	ctrlTray.OnClick(func() {
		if mx, ok := cursorX(); ok {
			if b := ctrlTray.Bounds(); b.Width > 0 {
				rel := (mx - float64(b.X)) / float64(b.Width)
				switch {
				case rel < 1.0/3.0:
					a.pl.Prev()
					return
				case rel >= 2.0/3.0:
					a.pl.Next()
					return
				}
			}
		}
		a.pl.TogglePlay()
	})
	a.trayCtrl = ctrlTray
	a.trayLastInit = false
	a.updateMenuBarControlsState()
}

func (a *app) destroyMenuBarControls() {
	if a.trayCtrl != nil {
		a.trayCtrl.Destroy()
		a.trayCtrl = nil
	}
	a.trayLastInit = false
	a.trayLastPlaying = false
	a.trayLastTrackID = ""
}

func (a *app) updateMenuBarControlsState() {
	if a.trayCtrl == nil || a.pl == nil {
		return
	}
	playing := a.pl.Playing()
	var trackID, trackName string
	if tr := a.pl.Current(); tr != nil {
		trackID = tr.ID
		trackName = tr.Name
	}
	if a.trayLastInit && playing == a.trayLastPlaying && trackID == a.trayLastTrackID {
		return
	}
	iconChanged := !a.trayLastInit || playing != a.trayLastPlaying
	a.trayLastInit = true
	a.trayLastPlaying = playing
	a.trayLastTrackID = trackID

	if iconChanged {
		icon := trayCtrlGroupPlayPNG()
		if playing {
			icon = trayCtrlGroupPausePNG()
		}
		_ = a.trayCtrl.SetIcon(icon, runtime.GOOS == "darwin")
	}

	tip := "上一首 / 播放 / 下一首"
	if playing {
		tip = "上一首 / 暂停 / 下一首"
	}
	if trackName != "" {
		tip += " · " + trackName
	}
	a.trayCtrl.SetToolTip(tip)
}

func (a *app) refreshTrayMenu() {
	if a.tray != nil {
		a.tray.SetMenu(a.trayMenu())
	}
}

func (a *app) trayMenu() *mygo.Menu {
	dockLabel := "仅在状态栏显示"
	if a.settings.AppIcon == "menubar" {
		dockLabel = "同时显示 Dock 图标"
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "打开完整主窗口", Click: func(*mygo.MenuItem, *mygo.Window) { a.showMain() }},
		{Label: "打开/收起迷你小窗", Click: func(*mygo.MenuItem, *mygo.Window) { a.togglePopover() }},
		mygo.Separator(),
		{Label: "播放 / 暂停", Click: func(*mygo.MenuItem, *mygo.Window) { a.pl.TogglePlay() }},
		{Label: "下一首", Click: func(*mygo.MenuItem, *mygo.Window) { a.pl.Next() }},
		{Label: "上一首", Click: func(*mygo.MenuItem, *mygo.Window) { a.pl.Prev() }},
		{Label: "喜欢 / 取消喜欢", Click: func(*mygo.MenuItem, *mygo.Window) {
			if tr := a.pl.Current(); tr != nil {
				a.local.ToggleLike(tr.ID)
				bump(a.libRev)
			}
		}},
		mygo.Separator(),
		{Label: dockLabel, Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.settings.AppIcon == "menubar" {
				a.settings.AppIcon = "dock-and-menubar"
			} else {
				a.settings.AppIcon = "menubar"
			}
			a.settings.save()
			bump(a.settingsRev)
			a.syncDock()
			a.refreshTrayMenu()
		}},
		{Label: "设置…", Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		mygo.Separator(),
		{Label: "退出 Lark", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
}

func (a *app) initPopover() {
	a.popWin = mygo.NewWindow(mygo.WindowOptions{
		Title:         "Lark 迷你小窗",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		DisableResize: true,
		Width:         popW,
		Height:        popHCollapsed,
		Content:       ui.View(a.popoverView),
	})
	configurePopoverPanel(a.popWin.NativeHandle())
	a.popWin.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			a.hidePopover()
		}
	})
	a.popWin.OnBlur(func() {
		if !a.popPinned.Peek() {
			a.hidePopover()
		}
	})
	a.popWin.OnHide(func() {
		a.popVisible.Set(false)
		go debug.FreeOSMemory()
	})
}

func (a *app) savePopoverPos() {
	if a.popWin == nil || !a.popPinned.Peek() {
		return
	}
	if x, top, ok := popoverTopLeft(a.popWin.NativeHandle()); ok {
		a.popLastX, a.popLastY, a.popHasPos = x, top, true
	}
}

func (a *app) showPopover(reposition bool) {
	if a.popWin == nil {
		return
	}
	h := a.popoverHeight()
	if reposition {
		positionPopoverAtCursor(a.popWin.NativeHandle(), popW, h)
	} else if a.popHasPos {
		positionPopoverAtTopLeft(a.popWin.NativeHandle(), a.popLastX, a.popLastY, popW, h)
	} else {
		resizePopoverPreservingTop(a.popWin.NativeHandle(), popW, h, false)
	}
	a.popWin.Show()
	a.popWin.Focus()
	a.popVisible.Set(true)
	mygo.App.Focus()
}

func (a *app) togglePopover() {
	if a.popWin == nil {
		return
	}
	if a.popWin.IsVisible() {
		a.hidePopover()
		return
	}
	a.popPinned.Set(false)
	a.showPopover(true)
}

func (a *app) hidePopover() {
	if a.popWin != nil && a.popWin.IsVisible() {
		a.savePopoverPos()
		a.popWin.Hide()
	}
	a.popVisible.Set(false)
}

func (a *app) popoverView() {
	c := ui.Current()
	c.SetThemes(appThemes())
	p := a.pal
	c.Root().Style(s.Background(s.Transparent))
	a.watchPlaybackClock(a.popVisible)



	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.popPanel.Peek() != popPanelNone {
			a.popPanel.Set(popPanelNone)
			a.syncPopoverSize(true)
			return
		}
		a.hidePopover()
	})
	ui.Shortcut(0, ui.KeySpace, a.pl.TogglePlay)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyM, func() {
		a.hidePopover()
		a.showMain()
	})
	ui.Shortcut(ui.Cmd, ui.KeyL, func() { a.togglePopPanel(popPanelLyrics) })
	ui.Shortcut(ui.Cmd, ui.KeyU, func() { a.togglePopPanel(popPanelQueue) })
	ui.Shortcut(ui.Cmd, ui.KeyRight, func() { a.pl.Next() })
	ui.Shortcut(ui.Cmd, ui.KeyLeft, func() { a.pl.Prev() })
	ui.Shortcut(ui.Cmd, ui.KeyUp, func() { a.stepVolume(0.1) })
	ui.Shortcut(ui.Cmd, ui.KeyDown, func() { a.stepVolume(-0.1) })

	card := ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Radius(14),
		s.Background(p.panel),
		s.BorderWidth(1), s.BorderColor(p.hairline),
		s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 24, Spread: -6, Color: p.cardShade}),
		s.Padding(10, 14, 10, 14),
		s.Gap(7),
	)
	card.Children(func() {
		// Row 1: Cover | Left-aligned Title & Artist | Top-right window controls
		ui.Row().Style(s.Height(48), s.NoShrink(true), s.Gap(10), s.Align(s.Start)).DragWindow().Children(func() {
			ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
				if tr == nil {
					a.cover("", 96, 48, 8)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(48), s.Justify(s.Center), s.Align(s.Start), s.Gap(2)).Children(func() {
						ui.Text("Lark").Style(s.FontSize(13.5), s.FontWeight(600), s.TextColor(p.muted), s.SingleLine(true))
						ui.Text("未在播放").Style(s.FontSize(11), s.TextColor(p.faint), s.SingleLine(true))
					})
					return
				}
				a.cover(tr.Album.ImageURL, 112, 48, 8).Style(
					s.Shadow(s.BoxShadow{X: 0, Y: 3, Blur: 10, Spread: -2, Color: p.cardShade}),
				)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(48), s.Justify(s.Center), s.Align(s.Start), s.Gap(2)).Children(func() {
					ui.Text(tr.Name).Style(s.FontSize(13.5), s.FontWeight(600), s.SingleLine(true)).TooltipTruncated()
					ui.Text(func() string {
						if errMsg := a.ps.err.Get(); errMsg != "" {
							return errMsg
						}
						sub := tr.ArtistNames()
						if tr.Album.Name != "" {
							if sub != "" {
								sub += " — " + tr.Album.Name
							} else {
								sub = tr.Album.Name
							}
						}
						if sub == "" {
							sub = "本地音频"
						}
						return sub
					}).Style(
						s.FontSize(11), s.SingleLine(true),
						s.TextColor(func() s.Color {
							if a.ps.err.Get() != "" {
								return p.danger
							}
							return p.muted
						}),
					)
				})
			})

			// Top-right window controls (Pin / Expand / Close) with comfortable hit targets
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(3)).Children(func() {
				pinBtn := ui.ButtonBase().Key("pop-pin").Style(
					s.Width(22), s.Height(22), s.Radius(999),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(func() s.Color {
						if a.popPinned.Get() {
							return p.accent.Alpha(0.16)
						}
						return s.Transparent
					}),
					s.Hover(s.Background(p.hover)),
					s.Pressed(s.Scale(0.90)),
					ui.Animate(transFast),
				).FocusRing(false).Label("固定/取消固定桌面小窗").Tooltip(func() string {
					if a.popPinned.Get() {
						return "取消固定悬浮"
					}
					return "固定在桌面悬浮"
				})
				pinBtn.Children(func() {
					ui.Icon(iconPin).Style(
						s.Width(11.5), s.Height(11.5),
						s.TextColor(func() s.Color {
							if a.popPinned.Get() {
								return p.accent
							}
							return p.faint
						}),
					)
				})
				pinBtn.OnClick(func() {
					next := !a.popPinned.Peek()
					a.popPinned.Set(next)
					if next {
						a.savePopoverPos()
					}
				})

				iconButton(iconExpand, 11.5, p.faint, "切回完整主窗口").Key("pop-expand").Tooltip("切回完整主窗口 (⌘⇧M)").Style(s.Width(22), s.Height(22)).OnClick(func() {
					a.hidePopover()
					a.showMain()
				})

				iconButton(iconX, 11.5, p.faint, "收起至状态栏").Key("pop-close").Tooltip("收起至状态栏 (Esc)").Style(s.Width(22), s.Height(22)).OnClick(a.hidePopover)
			})
		})

		// Row 2: Single-line progress row (fixed min-width timers prevent scrubber jitter)
		ui.Row().Style(s.Height(16), s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return clock(a.ps.pos.Get()) }).Style(
				s.FontSize(10), s.FontFeatures("tnum"), s.TextColor(p.faint), s.MinWidth(34), s.TextAlign(s.End), s.SingleLine(true), s.NoShrink(true),
			)
			a.scrubber(&a.popScrub, p.trackBg, p.accent, 12).Key("pop-scrub").Style(s.Grow(1))
			ui.Text(func() string {
				dur := a.ps.dur.Get()
				pos := a.ps.pos.Get()
				if dur <= 0 {
					return "0:00"
				}
				rem := max(0, dur-pos)
				return "-" + clock(rem)
			}).Style(
				s.FontSize(10), s.FontFeatures("tnum"), s.TextColor(p.faint), s.MinWidth(36), s.SingleLine(true), s.NoShrink(true),
			)
		})

		// Row 3: Unified MiniPlayer controls
		// [Volume] [Heart]   [Prev] [Solid Play/Pause] [Next]   [Lyrics] [Queue]
		ui.Row().Style(s.Height(34), s.NoShrink(true), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			// Left cluster: Volume toggle + Heart
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
				volOpen := ui.NewMemo(func() bool { return a.popPanel.Get() == popPanelVolume })
				volBtn := ui.ButtonBase().Key("pop-vol-btn").Style(
					s.Width(28), s.Height(28), s.Radius(7),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(func() s.Color {
						if volOpen.Get() {
							return p.press
						}
						return s.Transparent
					}),
					s.Hover(s.Background(p.hover)),
					s.Pressed(s.Scale(0.92)),
					ui.Animate(transFast),
				).FocusRing(false).Label("调节音量").Tooltip("调节音量")
				volBtn.Children(func() {
					ui.Icon(func() *ui.SVG { return volumeIcon(a.volume.Get()) }).Style(
						s.Width(14.5), s.Height(14.5),
						s.TextColor(func() s.Color {
							if volOpen.Get() {
								return p.text
							}
							return p.muted
						}),
					)
				})
				volBtn.OnClick(func() { a.togglePopPanel(popPanelVolume) })

				ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
					if tr == nil {
						ui.Box().Style(s.Width(28), s.Height(28))
						return
					}
					a.likeButton(tr, 14).Style(s.Width(28), s.Height(28), s.Radius(7))
				})
			})

			// Center cluster: Prev — Tactile Play/Pause — Next
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				prev := ui.ButtonBase().Key("pop-prev").Style(
					s.Width(28), s.Height(28), s.Radius(999),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(p.text),
					s.Hover(s.Background(p.hover)),
					s.Pressed(s.Scale(0.90)),
					ui.Animate(transFast),
				).FocusRing(false).Label("上一首").Tooltip("上一首 (⌘←)")
				prev.Children(func() { ui.Icon(iconPrev).Style(s.Width(14.5), s.Height(14.5)) })
				prev.OnClick(func() { a.pl.Prev() })

				playBtn := ui.ButtonBase().Key("pop-play").Style(
					s.Width(32), s.Height(32), s.Radius(999),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(p.text),
					s.TextColor(p.bg),
					s.Opacity(func() float32 {
						if a.ps.loading.Get() {
							return 0.65
						}
						return 1
					}),
					s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: -2, Color: p.cardShade}),
					s.Hover(s.Opacity(0.88)),
					s.Pressed(s.Scale(0.92)),
					ui.Animate(transFast),
				).FocusRing(false).Label("播放/暂停").Tooltip("播放/暂停 (Space)")
				playBtn.Children(func() {
					ui.Icon(func() *ui.SVG {
						if a.ps.playing.Get() {
							return iconPause
						}
						return iconPlay
					}).Style(
						s.Width(13.5), s.Height(13.5),
						s.Dynamic(func() s.Attr {
							if !a.ps.playing.Get() {
								return s.Margin(0, 0, 0, 1.2)
							}
							return s.Attr{}
						}),
					)
				})
				playBtn.OnClick(func() { a.pl.TogglePlay() })

				next := ui.ButtonBase().Key("pop-next").Style(
					s.Width(28), s.Height(28), s.Radius(999),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(p.text),
					s.Hover(s.Background(p.hover)),
					s.Pressed(s.Scale(0.90)),
					ui.Animate(transFast),
				).FocusRing(false).Label("下一首").Tooltip("下一首 (⌘→)")
				next.Children(func() { ui.Icon(iconNext).Style(s.Width(14.5), s.Height(14.5)) })
				next.OnClick(func() { a.pl.Next() })
			})

			// Right cluster: Lyrics toggle + Queue/Playlists toggle
			ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
				lrcOpen := ui.NewMemo(func() bool { return a.popPanel.Get() == popPanelLyrics })
				lrcBtn := ui.ButtonBase().Key("pop-lrc-btn").Style(
					s.Width(28), s.Height(28), s.Radius(7),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(func() s.Color {
						if lrcOpen.Get() {
							return p.press
						}
						return s.Transparent
					}),
					s.Hover(s.Background(p.hover)),
					s.Pressed(s.Scale(0.92)),
					ui.Animate(transFast),
				).FocusRing(false).Label("显示或隐藏歌词").Tooltip("同步歌词 (⌘L)")
				lrcBtn.Children(func() {
					ui.Icon(iconLyrics).Style(
						s.Width(14.5), s.Height(14.5),
						s.TextColor(func() s.Color {
							if lrcOpen.Get() {
								return p.text
							}
							return p.muted
						}),
					)
				})
				lrcBtn.OnClick(func() { a.togglePopPanel(popPanelLyrics) })

				qOpen := ui.NewMemo(func() bool { return a.popPanel.Get() == popPanelQueue })
				qBtn := ui.ButtonBase().Key("pop-q-btn").Style(
					s.Width(28), s.Height(28), s.Radius(7),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(func() s.Color {
						if qOpen.Get() {
							return p.press
						}
						return s.Transparent
					}),
					s.Hover(s.Background(p.hover)),
					s.Pressed(s.Scale(0.92)),
					ui.Animate(transFast),
				).FocusRing(false).Label("打开待播清单与歌单").Tooltip("待播清单与歌单 (⌘U)")
				qBtn.Children(func() {
					ui.Icon(iconQueue).Style(
						s.Width(14.5), s.Height(14.5),
						s.TextColor(func() s.Color {
							if qOpen.Get() {
								return p.text
							}
							return p.muted
						}),
					)
				})
				qBtn.OnClick(func() { a.togglePopPanel(popPanelQueue) })
			})
		})

		// Expandable panels (Volume / Lyrics / Queue & Playlists)
		ui.Dynamic(func() {
			switch a.popPanel.Get() {
			case popPanelVolume:
				ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
				ui.Row().Style(s.Height(26), s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(func() {
					a.volumeControl(218)
					ui.Spacer()
					ui.Text(func() string {
						return fmt.Sprintf("%d%%", int(a.volume.Get()*100+0.5))
					}).Style(s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(p.faint), s.SingleLine(true))
				})

			case popPanelLyrics:
				ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
				a.popoverLyricsPanel()

			case popPanelQueue:
				ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
				a.popoverQueueDrawer()
			}
		})
		a.toastOverlay(a.popToast, 10)
	})
}

func (a *app) popoverLyricsPanel() {
	p := a.pal
	ui.ScrollView().Key("pop-lyrics-scroll").TrackScroll(a.popLyricsScroll).Style(s.Grow(1), s.MinHeight(0), s.Padding(20, 2, 36, 2), s.Gap(4)).Children(func() {
		ui.Dynamic(func() {
			a.ps.lyricsRev.Get()
			lines, loaded := a.pl.Lyrics()
			if !loaded {
				ui.Box().Style(s.Padding(28, 8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("正在读取歌词…").Style(s.FontSize(12), s.TextColor(p.muted))
				})
				return
			}
			if len(lines) == 0 {
				ui.Box().Style(s.Padding(28, 8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("当前曲目暂无歌词").Style(s.FontSize(12), s.TextColor(p.muted))
				})
				return
			}
			lineEls := make([]ui.Element, len(lines))
			for i, line := range lines {
				idx := i
				line := line
				btn := ui.ButtonBase().Key(fmt.Sprintf("plrc-%d", idx)).Ref(&lineEls[idx]).Style(
					s.Padding(5, 8), s.Radius(6), s.Justify(s.Start),
					s.Hover(s.Background(p.hover)),
					ui.Animate(transFast),
				).FocusRing(false)
				btn.Children(func() {
					ui.Text(line.Text).Style(
						s.FontSize(12.5),
						s.FontWeight(func() s.Weight {
							if a.ps.lyricIdx.Get() == idx {
								return 600
							}
							return 400
						}),
						s.TextColor(func() s.Color {
							cur := a.ps.lyricIdx.Get()
							switch {
							case cur == idx:
								return p.accent
							case cur > idx:
								return p.faint
							default:
								return p.muted
							}
						}),
						s.LineHeight(1.38),
						ui.Animate(transFast),
					)
				})
				btn.OnClick(func() { a.pl.Seek(line.At) })
			}
			ui.Watch(a.ps.lyricIdx.Get, func(idx, _ int) {
				if idx >= 0 && idx < len(lineEls) && !a.popLyricsScroll.Scrolling() {
					lineEls[idx].ScrollIntoView(ui.ScrollIntoViewOptions{
						Align:     s.Center,
						Animation: &ui.Smooth,
					})
				}
			})
		})
	})
}

func (a *app) popoverQueueDrawer() {
	p := a.pal
	pl := a.pl

	// Segmented tabs + Shuffle / Repeat controls
	ui.Row().Style(s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Row().Style(
			s.Grow(1), s.Height(26), s.Padding(2.5), s.Radius(7.5),
			s.Background(p.subtle), s.Gap(2.5), s.Align(s.Stretch),
		).Children(func() {
			a.popTabButton(0, "待播清单")
			a.popTabButton(1, "歌单")
		})

		shuf := ui.ButtonBase().Key("pop-shuf").Style(
			s.Width(26), s.Height(26), s.Radius(7),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color {
				if a.ps.shuffle.Get() {
					return p.accent.Alpha(0.14)
				}
				return s.Transparent
			}),
			s.Hover(s.Background(p.hover)),
			ui.Animate(transFast),
		).FocusRing(false).Label("随机播放").Tooltip("随机播放")
		shuf.Children(func() {
			ui.Icon(iconShuffle).Style(s.Width(12.5), s.Height(12.5), s.TextColor(func() s.Color {
				if a.ps.shuffle.Get() {
					return p.accent
				}
				return p.muted
			}))
		})
		shuf.OnClick(func() { pl.ToggleShuffle() })

		rep := ui.ButtonBase().Key("pop-rep").Style(
			s.Width(26), s.Height(26), s.Radius(7),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color {
				if a.ps.repeat.Get() != player.RepeatOff {
					return p.accent.Alpha(0.14)
				}
				return s.Transparent
			}),
			s.Hover(s.Background(p.hover)),
			ui.Animate(transFast),
		).FocusRing(false).Label("循环模式").Tooltip("循环模式")
		rep.Children(func() {
			ui.Icon(func() *ui.SVG {
				if a.ps.repeat.Get() == player.RepeatOne {
					return iconRepeat1
				}
				return iconRepeat
			}).Style(s.Width(12.5), s.Height(12.5), s.TextColor(func() s.Color {
				if a.ps.repeat.Get() != player.RepeatOff {
					return p.accent
				}
				return p.muted
			}))
		})
		rep.OnClick(func() { pl.CycleRepeat() })
	})

	ui.ScrollView().Key("pop-list").TrackScroll(a.popScroll).Style(s.Grow(1), s.MinHeight(0), s.Gap(1.5)).Children(func() {
		ui.Dynamic(func() {
			if a.popTab.Get() == 0 {
				a.popoverQueueList()
			} else {
				a.popoverPlaylistList()
			}
		})
	})
}

func (a *app) popTabButton(idx int, label string) {
	p := a.pal
	active := ui.NewMemo(func() bool { return a.popTab.Get() == idx })
	b := ui.ButtonBase().Key(label).Style(
		s.Grow(1), s.Radius(5.5), s.Align(s.Center), s.Justify(s.Center),
		s.Background(func() s.Color {
			if active.Get() {
				return p.surface
			}
			return s.Transparent
		}),
		s.Dynamic(func() s.Attr {
			if active.Get() {
				return s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGBA(0, 0, 0, 0.08)})
			}
			return s.Attr{}
		}),
		ui.Animate(transFast),
	).FocusRing(false)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(500), s.SingleLine(true), s.TextColor(func() s.Color {
			if active.Get() {
				return p.text
			}
			return p.muted
		}))
	})
	b.OnClick(func() { a.popTab.Set(idx) })
}

func (a *app) popoverQueueList() {
	p := a.pal
	a.ps.queueRev.Get()
	q := a.pl.Queue()
	order, _ := a.pl.PlayOrder()
	cur := a.ps.track.Get()
	if len(q) == 0 || len(order) == 0 {
		ui.Box().Style(s.Padding(24, 8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("待播清单为空，可在「歌单」中点播").Style(s.FontSize(11.5), s.TextColor(p.muted))
		})
		return
	}
	for _, qi := range order {
		if qi < 0 || qi >= len(q) {
			continue
		}
		qIdx := qi
		tr := q[qIdx]
		isCur := sameTrack(cur, &tr)
		row := ui.ButtonBase().Key(tr.ID).Style(
			s.Height(36), s.Padding(0, 7), s.Gap(8), s.Radius(7), s.Align(s.Center),
			s.Background(func() s.Color {
				if isCur {
					return p.accent.Alpha(0.11)
				}
				return s.Transparent
			}),
			s.Hover(s.Background(p.hover)),
			ui.Animate(transFast),
		).FocusRing(false)
		row.Children(func() {
			a.cover(tr.Album.ImageURL, 48, 24, 5)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(0)).Children(func() {
				color := p.text
				weight := 500
				if isCur {
					color = p.accent
					weight = 600
				}
				ui.Text(tr.Name).Style(s.FontSize(12), s.FontWeight(weight), s.TextColor(color), s.SingleLine(true))
				if ar := tr.ArtistNames(); ar != "" {
					ui.Text(ar).Style(s.FontSize(10.5), s.TextColor(p.muted), s.SingleLine(true))
				}
			})
			ui.Text(clock(tr.Length())).Style(s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(p.faint), s.SingleLine(true), s.NoShrink(true))
		})
		row.OnClick(func() { a.pl.Jump(qIdx) })
	}
}

func (a *app) popoverPlaylistList() {
	p := a.pal
	a.libRev.Get()
	addRow := func(key string, icon *ui.SVG, title string, count int, play func()) {
		row := ui.ButtonBase().Key(key).Style(
			s.Height(34), s.Padding(0, 8), s.Gap(8), s.Radius(7), s.Align(s.Center),
			s.Hover(s.Background(p.hover)),
			ui.Animate(transFast),
		).FocusRing(false)
		row.Children(func() {
			ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(p.muted))
			ui.Text(title).Style(s.FontSize(12), s.FontWeight(500), s.Grow(1), s.SingleLine(true))
			ui.Textf("%d 首", count).Style(s.FontSize(10.5), s.TextColor(p.faint), s.SingleLine(true), s.NoShrink(true))
		})
		row.OnClick(play)
	}
	all := a.local.AllTracks()
	addRow("all", iconNote, "全部歌曲", len(all), func() {
		if len(all) > 0 {
			a.pl.PlayQueue(all, 0)
			a.popTab.Set(0)
		}
	})
	liked := a.local.LikedTracks()
	addRow("liked", iconHeart, "我的最爱", len(liked), func() {
		if len(liked) > 0 {
			a.pl.PlayQueue(liked, 0)
			a.popTab.Set(0)
		}
	})
	recent := a.local.RecentTracks()
	addRow("recent", iconHistory, "最近播放", len(recent), func() {
		if len(recent) > 0 {
			a.pl.PlayQueue(recent, 0)
			a.popTab.Set(0)
		}
	})
	for _, pl := range a.local.Playlists() {
		pl := pl
		addRow("pl-"+pl.ID, iconPlaylist, pl.Name, pl.TrackCount, func() {
			if full, err := a.local.Playlist(pl.ID); err == nil && len(full.Tracks) > 0 {
				a.pl.PlayQueue(full.Tracks, 0)
				a.popTab.Set(0)
			}
		})
	}
}
