package app

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lark/internal/local"
	"lark/internal/music"
)

const (
	sidebarW   = 200
	playerBarH = 80
	topStripH  = 44
)

func (a *app) mainView() {
	c := ui.Current()
	c.SetThemes(appThemes())
	p := a.pal
	a.watchPlaybackClock(a.mainVisible)

	vib := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vib.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(p.bg)
	}))

	// Global keyboard shortcuts
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		a.showLyrics.Set(false)
		a.searchBox.Focus()
	})
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyM, a.switchToMini)
	ui.Shortcut(ui.Cmd, ui.KeyL, func() { a.showLyrics.Set(!a.showLyrics.Peek()) })
	ui.Shortcut(ui.Cmd, ui.KeyU, func() {
		a.showLyrics.Set(false)
		if a.route.Peek().kind == navQueue {
			a.route.Set(navRoute{kind: navAll})
		} else {
			a.route.Set(navRoute{kind: navQueue})
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyRight, func() { a.pl.Next() })
	ui.Shortcut(ui.Cmd, ui.KeyLeft, func() { a.pl.Prev() })
	ui.Shortcut(ui.Cmd, ui.KeyUp, func() { a.stepVolume(0.1) })
	ui.Shortcut(ui.Cmd, ui.KeyDown, func() { a.stepVolume(-0.1) })
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.showLyrics.Peek() {
			a.showLyrics.Set(false)
			return
		}
		if a.query.Peek() != "" {
			a.query.Set("")
		}
	})

	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && ev.Key == ui.KeySpace &&
			!a.searchBox.Focused() &&
			!a.plDialogOpen.Peek() &&
			!a.delDialogOpen.Peek() &&
			!a.rmFolderDialogOpen.Peek() &&
			!a.metaDialogOpen.Peek() {
			a.pl.TogglePlay()
			return true
		}
		return false
	})

	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			// Left sidebar (full-height, no stray horizontal divider to clash with right bottom bar)
			side := ui.Column().Style(
				s.Width(sidebarW), s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					if !vib.Get() {
						return s.Background(p.sidebar)
					}
					return s.Attr{}
				}),
			)
			side.Children(func() { a.sidebarView() })

			ui.Box().Style(s.Width(1), s.NoShrink(true), s.Background(p.hairline))

			// Right main area + bottom player bar
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Background(p.bg)).Children(func() {
				// Draggable top strip with explicit mode-switch button
				ui.Row().Style(
					s.Height(topStripH), s.NoShrink(true), s.Padding(0, 16, 0, 24), s.Align(s.Center), s.Gap(8),
				).DragWindow().Children(func() {
					ui.Text(func() string { return a.currentViewTitle() }).Style(
						s.FontSize(14), s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
					).TooltipTruncated()
					ui.Dynamic(func() {
						a.libRev.Get()
						if a.local.Scanning() {
							ui.Text("扫描曲库中…").Style(s.FontSize(11.5), s.TextColor(p.muted), s.NoShrink(true))
						}
					})
					// Quick sleep timer indicator & toggle
					sleepBtn := ui.ButtonBase().Key("sleep-timer").Style(
						s.Height(28), s.Padding(0, 8), s.Radius(8), s.Gap(4),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
						s.Background(func() s.Color {
							if a.sleepMins.Get() > 0 {
								return p.accent.Alpha(0.12)
							}
							return s.Transparent
						}),
						s.Hover(s.Background(p.hover)),
						s.Pressed(s.Scale(0.96)),
						ui.Animate(transFast),
					).FocusRing(false).Label("睡眠定时").Tooltip(func() string {
						if m := a.sleepMins.Get(); m > 0 {
							return fmt.Sprintf("睡眠定时：%d 分钟后暂停（点击切换）", m)
						}
						return "睡眠定时：关闭（点击设为 15/30/60 分钟）"
					})
					sleepBtn.Children(func() {
						ui.Icon(iconTimer).Style(s.Width(14), s.Height(14), s.TextColor(func() s.Color {
							if a.sleepMins.Get() > 0 {
								return p.accent
							}
							return p.muted
						}))
						ui.Show(func() bool { return a.sleepMins.Get() > 0 }, func() {
							ui.Text(func() string { return fmt.Sprintf("%dm", a.sleepMins.Get()) }).Style(
								s.FontSize(11), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(p.accent), s.SingleLine(true),
							)
						})
					})
					sleepBtn.OnClick(a.cycleSleepTimer)
					iconButton(iconMini, 15, p.muted, "切换到迷你小窗").Key("to-mini").Tooltip("切换到迷你小窗 (⌘⇧M)").OnClick(a.switchToMini)
				})

				// Main content or Lyrics overlay
				ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Show(a.showLyrics, func() {
						a.lyricsView()
					}, func() {
						a.contentView()
					})
				})

				ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(p.hairline))
				a.bottomBar()
			})
		})
		a.toastOverlay(a.toast, playerBarH+16)
	})

	a.playlistDialog()
	a.deleteDialog()
	a.rmFolderDialog()
	a.metaDialog()
}

func (a *app) currentViewTitle() string {
	a.libRev.Get()
	a.ps.queueRev.Get()
	if a.showLyrics.Get() {
		if tr := a.ps.track.Get(); tr != nil {
			return tr.Name
		}
		return "歌词"
	}
	if q := strings.TrimSpace(a.query.Get()); q != "" {
		return fmt.Sprintf("搜索 “%s”", q)
	}
	r := a.route.Get()
	switch r.kind {
	case navAll:
		return fmt.Sprintf("全部歌曲 (%d)", a.local.TrackCount())
	case navLiked:
		return fmt.Sprintf("我的最爱 (%d)", len(a.local.LikedTracks()))
	case navRecent:
		return fmt.Sprintf("最近播放 (%d)", len(a.local.RecentTracks()))
	case navQueue:
		order, _ := a.pl.PlayOrder()
		return fmt.Sprintf("待播清单 (%d)", len(order))
	case navPlaylist:
		if pl, err := a.local.Playlist(r.id); err == nil {
			return fmt.Sprintf("%s (%d)", pl.Name, len(pl.Tracks))
		}
		return "播放列表"
	case navFolder:
		return filepath.Base(r.id)
	case navFolders:
		return "音乐文件夹"
	case navSettings:
		return "设置"
	}
	return "Lark"
}

func appearanceLabel(mode string) string {
	switch mode {
	case "dark":
		return "深色"
	case "light":
		return "浅色"
	default:
		return "跟随系统"
	}
}

func (a *app) sidebarView() {
	p := a.pal
	tb := ui.Current().TitleBar()
	searchFocused := ui.NewSignal(false)

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Gap(4),
		s.Dynamic(func() s.Attr {
			top := float32(16)
			if tb.Get().Left > 0 {
				top = topStripH + 4
			}
			return s.Padding(top, 12, 12, 12)
		}),
	).DragWindow().Children(func() {
		// Search field (flow layout with focus ring & clear button)
		ui.Row().Style(
			s.Height(32), s.Radius(8), s.Background(p.surface),
			s.Padding(0, 8, 0, 8), s.Gap(8),
			s.BorderWidth(1),
			s.BorderColor(func() s.Color {
				if searchFocused.Get() {
					return p.accent.Alpha(0.65)
				}
				return p.hairline
			}),
			s.Align(s.Center), s.Margin(0, 0, 8, 0),
			ui.Animate(transFast),
		).Children(func() {
			ui.Icon(iconSearch).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.TextColor(func() s.Color {
				if searchFocused.Get() {
					return p.accent
				}
				return p.muted
			}))
			ui.TextInputBase(a.query).
				Placeholder("搜索歌曲 / 歌手…").
				Key("main-search").
				Ref(&a.searchBox).
				OnFocus(func(in bool) { searchFocused.Set(in) }).
				Style(s.Grow(1), s.MinWidth(0), s.FontSize(12.5))
			ui.Show(func() bool { return a.query.Get() != "" }, func() {
				clearBtn := ui.ButtonBase().Key("search-clear").Style(
					s.Width(20), s.Height(20), s.Radius(6), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(p.muted),
					s.Hover(s.Background(p.press), s.TextColor(p.text)),
					s.Enter(s.Opacity(0)),
					ui.Animate(transFade),
				).FocusRing(false).Label("清空搜索").Tooltip("清空搜索 (Esc)")
				clearBtn.Children(func() { ui.Icon(iconX).Style(s.Width(11), s.Height(11)) })
				clearBtn.OnClick(func() { a.query.Set("") })
			})
		})

		// Primary navigation
		a.navButton(iconNote, "全部歌曲", 0, navRoute{kind: navAll})
		a.navButton(iconHeart, "我的最爱", 0, navRoute{kind: navLiked})
		a.navButton(iconHistory, "最近播放", 0, navRoute{kind: navRecent})
		a.navButton(iconQueue, "待播清单", 0, navRoute{kind: navQueue})

		// Playlists section header
		ui.Row().Style(s.Align(s.Center), s.Margin(12, 0, 4, 8)).Children(func() {
			ui.Text("播放列表").Style(s.FontSize(11), s.FontWeight(500), s.TextColor(p.faint), s.Grow(1))
			iconButton(iconPlus, 13, p.muted, "新建播放列表").Key("new-pl").Tooltip("新建播放列表").Style(s.Width(24), s.Height(24)).OnClick(func() {
				a.openCreatePlaylist("")
			})
		})

		// Scrollable custom playlists
		ui.ScrollView().Key("side-pls").Style(s.Grow(1), s.Gap(4)).Children(func() {
			ui.Dynamic(func() {
				a.libRev.Get()
				pls := a.local.Playlists()
				if len(pls) == 0 {
					ui.Text("点击 + 创建歌单").Style(s.FontSize(11.5), s.TextColor(p.faint), s.Padding(8, 8))
					return
				}
				for _, pl := range pls {
					pl := pl
					r := navRoute{kind: navPlaylist, id: pl.ID}
					b := a.navButton(iconPlaylist, pl.Name, pl.TrackCount, r)
					b.ContextMenu(func(m *ui.Menu) {
						m.Item("重命名…").OnClick(func() { a.openRenamePlaylist(pl) })
						m.Separator()
						m.Item("删除播放列表…").OnClick(func() { a.openDeletePlaylist(pl) })
					})
				}
			})
		})

		// Footer: Settings (separated by whitespace rather than a floating divider)
		ui.Box().Style(s.Margin(8, 0, 0, 0)).Children(func() {
			a.navButton(iconSettings, "设置", 0, navRoute{kind: navSettings})
		})
	})
}

func (a *app) navButton(icon *ui.SVG, label string, badge int, target navRoute) ui.Element {
	p := a.pal
	selected := ui.NewMemo(func() bool {
		return !a.showLyrics.Get() && strings.TrimSpace(a.query.Get()) == "" && a.route.Get() == target
	})
	b := ui.ButtonBase().Key(fmt.Sprintf("nav-%d-%s", target.kind, target.id)).Style(
		s.Height(32), s.Padding(0, 8), s.Gap(8), s.Radius(8),
		s.Align(s.Center), s.Justify(s.Start),
		s.Background(func() s.Color {
			if selected.Get() {
				return p.press
			}
			return s.Transparent
		}),
		s.Hover(s.Background(p.hover)),
		ui.Animate(transFast),
	).FocusRing(false).Label(label)
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(15), s.Height(15), s.NoShrink(true), s.TextColor(func() s.Color {
			if selected.Get() {
				return p.accent
			}
			return p.muted
		}))
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).TooltipTruncated()
		if badge > 0 {
			ui.Textf("%d", badge).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(p.faint), s.NoShrink(true))
		}
	})
	b.OnClick(func() {
		a.showLyrics.Set(false)
		a.query.Set("")
		a.route.Set(target)
	})
	return b
}

func (a *app) contentView() {
	ui.Dynamic(func() {
		a.libRev.Get()
		q := strings.TrimSpace(a.query.Get())
		r := a.route.Get()

		if q != "" {
			tracks := a.local.SearchTracks(q)
			a.trackListView(tracks, "", "没有匹配的本地歌曲", true)
			return
		}

		switch r.kind {
		case navFolders:
			a.foldersView()
		case navSettings:
			a.settingsView()
		case navAll:
			if len(a.local.Folders()) == 0 {
				a.emptyLibraryView()
				return
			}
			a.trackListView(a.local.AllTracks(), "", "当前文件夹中没有可播放的音频文件", true)
		case navLiked:
			a.trackListView(a.local.LikedTracks(), "", "还没有喜欢的歌曲，点一下红心即可收藏", true)
		case navRecent:
			a.trackListView(a.local.RecentTracks(), "", "还没有播放记录，先放一首歌听听吧", false)
		case navQueue:
			a.queueListView()
		case navPlaylist:
			pl, err := a.local.Playlist(r.id)
			if err != nil {
				a.emptyHintView("播放列表不存在")
				return
			}
			a.trackListView(pl.Tracks, pl.ID, "这个播放列表还是空的，在任意歌曲上右键即可加入", true)
		case navFolder:
			a.trackListView(a.local.TracksInFolder(r.id), "", "该文件夹下暂无音频文件", true)
		}
	})
}

func (a *app) queueListView() {
	p := a.pal
	a.ps.queueRev.Get()
	q := a.pl.Queue()
	order, at := a.pl.PlayOrder()
	if len(q) == 0 || len(order) == 0 {
		a.emptyHintView("待播清单为空，从曲库或歌单中点播一首歌开始")
		return
	}
	ordered := make([]music.Track, 0, len(order))
	for _, qi := range order {
		if qi >= 0 && qi < len(q) {
			ordered = append(ordered, q[qi])
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		var listEl *ui.ListElement[music.Track, string]
		locateIdx := func() int {
			if at >= 0 && at < len(ordered) {
				return at
			}
			if tr := a.ps.track.Get(); tr != nil {
				return slices.IndexFunc(ordered, func(t music.Track) bool { return t.ID == tr.ID })
			}
			return -1
		}
		ui.Show(func() bool { return locateIdx() >= 0 }, func() {
			ui.Row().Style(s.Padding(4, 24, 8, 24), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
				pillButton(iconLocate, "定位当前", p.surface, p.muted).Key("queue-locate-cur").Tooltip("滚动到正在播放的歌曲").OnClick(func() {
					if idx := locateIdx(); idx >= 0 && listEl != nil {
						listEl.ScrollTo(idx, s.Center, ui.Smooth)
					}
				})
			})
		})
		l := ui.List(ordered, func(t music.Track) string { return t.ID }, func(t music.Track, row ui.ListRow) {
			pos := row.Index()
			qIdx := order[pos]
			a.trackRowViewWithAction(ordered, pos, "", func() {
				a.pl.Jump(qIdx)
			})
		}).Style(s.Grow(1), s.Padding(4, 12, 12, 12))
		l.Key(fmt.Sprintf("queue-list-%d-%d", len(ordered), a.ps.queueRev.Peek())).TrackScroll(a.listScroll)
		listEl = l
	})
}

func (a *app) emptyLibraryView() {
	p := a.pal
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(24),
	).Children(func() {
		ui.Box().Style(
			s.Width(56), s.Height(56), s.Radius(12), s.Background(p.subtle), s.BorderWidth(1), s.BorderColor(p.hairline), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(iconFolder).Style(s.Width(24), s.Height(24), s.TextColor(p.muted))
		})
		ui.Text("添加你的本地音乐文件夹").Style(s.FontSize(16), s.FontWeight(600))
		ui.Text("支持多文件夹加载 MP3、FLAC、M4A、AAC、OGG、WAV，自动读取封面与 .lrc 歌词").Style(
			s.FontSize(12.5), s.TextColor(p.muted), s.LineHeight(1.5), s.TextAlign(s.Center), s.MaxWidth(360),
		)
		pillButton(iconPlus, "选择文件夹", p.accent, p.onAccent).Key("empty-add-folder").Style(s.Margin(8, 0, 0, 0), s.BorderWidth(0)).OnClick(a.addMusicFolders)
	})
}

func (a *app) emptyHintView(msg string) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
		ui.Text(msg).Style(s.FontSize(13), s.TextColor(a.pal.muted), s.LineHeight(1.5), s.TextAlign(s.Center))
	})
}

func (a *app) foldersView() {
	p := a.pal
	folders := a.local.Folders()
	ui.ScrollView().Key("folders-view").Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12, 24, 24, 24), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(640), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				pillButton(iconPlus, "添加文件夹", p.accent, p.onAccent).Key("add-folder").Style(s.BorderWidth(0)).OnClick(a.addMusicFolders)
				pillButton(iconRefresh, "重新扫描", p.surface, p.text).Key("rescan").OnClick(func() {
					a.local.Rescan()
					a.showToast("正在重新扫描曲库…")
				})
				ui.Spacer()
				ui.Textf("共 %d 首本地音频", a.local.TrackCount()).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(p.muted))
			})
			if len(folders) == 0 {
				ui.Text("尚未添加任何音乐文件夹").Style(s.FontSize(13), s.TextColor(p.muted), s.Padding(16, 4))
				return
			}
			ui.Column().Style(
				s.Width(s.Fill), s.Radius(12), s.Background(p.surface),
				s.BorderWidth(1), s.BorderColor(p.hairline),
			).Children(func() {
				for i, dir := range folders {
					dir := dir
					count := len(a.local.TracksInFolder(dir))
					if i > 0 {
						ui.Box().Style(s.Height(1), s.Background(p.hairline))
					}
					row := ui.Row().Key(dir).Style(
						s.Padding(12, 16), s.Align(s.Center), s.Gap(12),
					)
					row.Children(func() {
						ui.Icon(iconFolder).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(p.accent))
						info := ui.ButtonBase().Style(
							s.Grow(1), s.MinWidth(0), s.Direction(s.Vertical), s.Align(s.Start), s.Gap(2),
						).FocusRing(false)
						info.Children(func() {
							ui.Text(filepath.Base(dir)).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true)).TooltipTruncated()
							ui.Text(fmt.Sprintf("%s · %d 首", dir, count)).Style(s.FontSize(11.5), s.FontFeatures("tnum"), s.TextColor(p.muted), s.SingleLine(true)).TooltipTruncated()
						})
						info.OnClick(func() { a.route.Set(navRoute{kind: navFolder, id: dir}) })

						iconButton(iconTrash, 14, p.muted, "移除文件夹").Key("rm-" + dir).Tooltip("移除文件夹").OnClick(func() {
							a.rmFolderPath = dir
							a.rmFolderDialogOpen.Set(true)
						})
					})
				}
			})
		})
	})
}

func sortModeLabel(mode int) string {
	switch mode {
	case 1:
		return "按歌名"
	case 2:
		return "按歌手"
	case 3:
		return "按时长"
	default:
		return "默认排序"
	}
}

func sortTracks(in []music.Track, mode int) []music.Track {
	if mode == 0 || len(in) <= 1 {
		return in
	}
	out := slices.Clone(in)
	slices.SortStableFunc(out, func(a, b music.Track) int {
		switch mode {
		case 1:
			return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		case 2:
			if c := cmp.Compare(strings.ToLower(a.ArtistNames()), strings.ToLower(b.ArtistNames())); c != 0 {
				return c
			}
			return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		case 3:
			return cmp.Compare(a.Duration, b.Duration)
		default:
			return 0
		}
	})
	return out
}

func (a *app) trackListView(tracks []music.Track, playlistID, emptyMsg string, allowSort bool) {
	p := a.pal
	if len(tracks) == 0 {
		a.emptyHintView(emptyMsg)
		return
	}
	mode := 0
	if allowSort {
		mode = a.sortMode.Get()
	}
	shown := sortTracks(tracks, mode)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		var listEl *ui.ListElement[music.Track, string]
		curIdx := ui.NewMemo(func() int {
			tr := a.ps.track.Get()
			if tr == nil {
				return -1
			}
			return slices.IndexFunc(shown, func(t music.Track) bool { return t.ID == tr.ID })
		})

		// Quick action header
		ui.Row().Style(s.Padding(4, 24, 12, 24), s.Gap(8), s.Align(s.Center)).Children(func() {
			pillButton(iconPlay, "播放全部", p.accent, p.onAccent).Key("play-all").Style(s.BorderWidth(0)).OnClick(func() {
				if a.pl.Shuffle() {
					a.pl.ToggleShuffle()
				}
				a.pl.PlayQueue(shown, 0)
			})
			pillButton(iconShuffle, "随机播放", p.surface, p.text).Key("shuffle-all").OnClick(func() {
				a.pl.PlayShuffled(shown)
			})
			ui.Spacer()
			ui.Show(func() bool { return curIdx.Get() >= 0 }, func() {
				pillButton(iconLocate, "定位当前", p.surface, p.muted).Key("locate-cur").Tooltip("滚动到正在播放的歌曲").OnClick(func() {
					if idx := curIdx.Peek(); idx >= 0 && listEl != nil {
						listEl.ScrollTo(idx, s.Center, ui.Smooth)
					}
				})
			})
			if allowSort {
				pillButton(iconSort, sortModeLabel(mode), p.surface, p.muted).Key("sort-btn").Tooltip("切换列表排序方式").OnClick(func() {
					a.sortMode.Set((a.sortMode.Peek() + 1) % 4)
				})
			}
		})

		l := ui.List(shown, func(t music.Track) string { return t.ID }, func(t music.Track, row ui.ListRow) {
			idx := row.Index()
			a.trackRowViewWithAction(shown, idx, playlistID, func() {
				a.pl.PlayTrack(shown, idx)
			})
		}).Style(s.Grow(1), s.Padding(0, 16, 16, 16))
		l.Key(fmt.Sprintf("list-%d-%s-%d-%d", a.route.Peek().kind, playlistID, mode, len(shown))).TrackScroll(a.listScroll)
		listEl = l
	})
}

func (a *app) trackRowViewWithAction(tracks []music.Track, i int, playlistID string, onPlay func()) {
	p := a.pal
	tr := tracks[i]
	isCur := ui.NewMemo(func() bool { return sameTrack(a.ps.track.Get(), &tr) })
	rowHovered := ui.NewSignal(false)

	row := ui.ButtonBase().Key(tr.ID).Style(
		s.Height(48), s.Padding(0, 8), s.Gap(12), s.Radius(8), s.Align(s.Center),
		s.Background(func() s.Color {
			if isCur.Get() {
				return p.accent.Alpha(0.10)
			}
			return s.Transparent
		}),
		s.Hover(s.Background(p.hover)),
		ui.Animate(transFast),
	).FocusRing(false).Label(tr.Name).ContextMenu(a.trackContextMenu(&tr, playlistID))
	row.OnHover(func(in bool) { rowHovered.Set(in) })

	row.Children(func() {
		// Index or Playing/Paused indicator
		ui.Box().Style(s.Width(24), s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			ui.Show(isCur, func() {
				ui.Icon(func() *ui.SVG {
					if a.ps.playing.Get() {
						return iconPlay
					}
					return iconPause
				}).Style(s.Width(11.5), s.Height(11.5), s.TextColor(p.accent))
			}, func() {
				ui.Textf("%d", i+1).Style(
					s.FontSize(12), s.FontFeatures("tnum"), s.TextAlign(s.End), s.TextColor(p.faint),
				)
			})
		})

		a.cover(tr.Album.ImageURL, 80, 34, 6)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(tr.Name).Style(
				s.FontSize(13.5), s.FontWeight(500), s.SingleLine(true),
				s.TextColor(func() s.Color {
					if isCur.Get() {
						return p.accent
					}
					return p.text
				}),
			).TooltipTruncated()
			sub := tr.ArtistNames()
			if tr.Album.Name != "" {
				if sub != "" {
					sub += " · " + tr.Album.Name
				} else {
					sub = tr.Album.Name
				}
			}
			if sub == "" && tr.Path != "" {
				sub = filepath.Base(filepath.Dir(tr.Path))
			}
			ui.Text(sub).Style(s.FontSize(11.5), s.TextColor(p.muted), s.SingleLine(true))
		})
		a.likeButtonConditional(&tr, 14, rowHovered)
		ui.Text(clock(tr.Length())).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(p.faint), s.MinWidth(44), s.TextAlign(s.End), s.SingleLine(true), s.NoShrink(true))
	})
	row.OnClick(onPlay)
}

func (a *app) trackContextMenu(tr *music.Track, currentPlaylistID string) func(m *ui.Menu) {
	t := *tr
	return func(m *ui.Menu) {
		likeLabel := "加入我的最爱"
		if a.local.IsLiked(t.ID) {
			likeLabel = "取消喜欢"
		}
		m.Item(likeLabel).OnClick(func() {
			liked := a.local.ToggleLike(t.ID)
			bump(a.libRev)
			if liked {
				a.showToast("已加入我的最爱")
			} else {
				a.showToast("已取消喜欢")
			}
		})
		m.Separator()
		for _, pl := range a.local.Playlists() {
			pl := pl
			m.Item("添加到「" + pl.Name + "」").OnClick(func() {
				if err := a.local.AddToPlaylist(pl.ID, t.ID); err == nil {
					a.showToast("已添加到「" + pl.Name + "」")
					bump(a.libRev)
				}
			})
		}
		m.Item("新建播放列表并添加…").OnClick(func() {
			a.openCreatePlaylist(t.ID)
		})
		if currentPlaylistID != "" {
			m.Separator()
			m.Item("从当前播放列表移除").OnClick(func() {
				_ = a.local.RemoveFromPlaylist(currentPlaylistID, t.ID)
				bump(a.libRev)
			})
		}
		m.Separator()
		m.Item("编辑歌曲信息…").OnClick(func() {
			a.openEditMeta(t)
		})
		if t.Path != "" {
			m.Item("在访达中显示文件").OnClick(func() {
				revealInFolder(t.Path)
			})
		}
	}
}

func (a *app) likeButton(tr *music.Track, size float32) ui.Element {
	return a.likeButtonConditional(tr, size, nil)
}

func (a *app) likeButtonConditional(tr *music.Track, size float32, hoverShow *ui.Signal[bool]) ui.Element {
	id := tr.ID
	p := a.pal
	liked := ui.NewMemo(func() bool {
		a.libRev.Get()
		return a.local.IsLiked(id)
	})
	b := iconButtonDyn(
		func() *ui.SVG {
			if liked.Get() {
				return iconHeartFill
			}
			return iconHeart
		},
		size,
		func() s.Color {
			if liked.Get() {
				return p.heart
			}
			return p.faint
		},
		func() string {
			if liked.Get() {
				return "取消喜欢"
			}
			return "喜欢"
		},
	)
	if hoverShow != nil {
		b.Style(s.Opacity(func() float32 {
			if liked.Get() || hoverShow.Get() {
				return 1
			}
			return 0
		}), ui.Animate(transFade))
	}
	b.OnClick(func() {
		a.local.ToggleLike(id)
		bump(a.libRev)
	})
	return b
}

func (a *app) lyricsView() {
	p := a.pal
	tr := a.ps.track.Get()
	if tr == nil {
		a.emptyHintView("播放一首歌曲以查看封面与歌词")
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16, 24, 16, 24), s.Gap(24), s.Align(s.Stretch)).Children(func() {
		// Left: Cover + track info
		ui.Column().Style(s.Width(208), s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center), s.Gap(12)).Children(func() {
			a.cover(tr.Album.ImageURL, 420, 192, 12).Style(
				s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: -2, Color: p.floatShade}),
			)
			ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Text(tr.Name).Style(s.FontSize(15), s.FontWeight(600), s.TextAlign(s.Center), s.MaxLines(2))
				if ar := tr.ArtistNames(); ar != "" {
					ui.Text(ar).Style(s.FontSize(12.5), s.TextColor(p.muted), s.SingleLine(true))
				}
				if tr.Album.Name != "" {
					ui.Text(tr.Album.Name).Style(s.FontSize(11.5), s.TextColor(p.faint), s.SingleLine(true))
				}
			})
		})

		// Right: Synced clickable lyrics with smooth auto-scroll and zero full-list rebuilds
		ui.ScrollView().Key("lyrics-scroll-"+tr.ID).TrackScroll(a.lyricScroll).Style(
			s.Grow(1), s.Padding(64, 8, 96, 8), s.Gap(8),
		).Children(func() {
			ui.Dynamic(func() {
				a.ps.lyricsRev.Get()
				lines, loaded := a.pl.Lyrics()
				if !loaded {
					ui.Column().Style(s.Width(s.Fill), s.Padding(64, 12), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("正在读取歌词…").Style(s.FontSize(13), s.TextColor(p.muted))
					})
					return
				}
				if len(lines) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Padding(64, 12), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("暂无同步歌词（支持同目录 .lrc 或内嵌 LRC 标签）").Style(s.FontSize(13), s.TextColor(p.muted), s.LineHeight(1.5), s.TextAlign(s.Center))
					})
					return
				}

				lineEls := make([]ui.Element, len(lines))
				for i, line := range lines {
					idx := i
					line := line
					btn := ui.ButtonBase().Key(fmt.Sprintf("lrc-%d", idx)).Ref(&lineEls[idx]).Style(
						s.Padding(8, 12), s.Radius(8), s.Justify(s.Start),
						s.Hover(s.Background(p.hover)),
						ui.Animate(transFast),
					).FocusRing(false)
					btn.Children(func() {
						ui.Column().Style(s.Gap(4)).Children(func() {
							ui.Text(line.Text).Style(
								s.FontSize(func() float32 {
									if a.ps.lyricIdx.Get() == idx {
										return 17
									}
									return 14.5
								}),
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
								s.LineHeight(1.5),
								ui.Animate(transFast),
							)
							if line.Translation != "" {
								ui.Text(line.Translation).Style(s.FontSize(12), s.LineHeight(1.5), s.TextColor(p.faint))
							}
						})
					})
					btn.OnClick(func() { a.pl.Seek(line.At) })
				}

				ui.Watch(a.ps.lyricIdx.Get, func(idx, _ int) {
					if idx >= 0 && idx < len(lineEls) && !a.lyricScroll.Scrolling() {
						lineEls[idx].ScrollIntoView(ui.ScrollIntoViewOptions{
							Align:     s.Center,
							Animation: &ui.Smooth,
						})
					}
				})
			})
		})
	})
}

func (a *app) bottomBar() {
	p := a.pal
	ui.Row().Style(
		s.Height(playerBarH), s.NoShrink(true), s.Padding(0, 12), s.Gap(12), s.Align(s.Center),
		s.Background(p.bg),
	).Children(func() {
		// Current track info (flexible width so 640px–780px windows never overflow)
		ui.Row().Style(s.Grow(1), s.MinWidth(116), s.MaxWidth(208), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
				if tr == nil {
					a.cover("", 80, 44, 8)
					ui.Text("未在播放").Style(s.FontSize(12.5), s.TextColor(p.muted), s.SingleLine(true))
					return
				}
				covBtn := ui.ButtonBase().Key("bar-cov").FocusRing(false).Label("查看歌词").Tooltip("查看封面与歌词 (⌘L)").OnClick(func() {
					a.showLyrics.Set(!a.showLyrics.Peek())
				})
				covBtn.Children(func() { a.cover(tr.Album.ImageURL, 96, 44, 8) })

				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(tr.Name).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true)).TooltipTruncated()
					ui.Text(func() string {
						if errMsg := a.ps.err.Get(); errMsg != "" {
							return errMsg
						}
						return tr.ArtistNames()
					}).Style(
						s.FontSize(11.5), s.SingleLine(true),
						s.TextColor(func() s.Color {
							if a.ps.err.Get() != "" {
								return p.danger
							}
							return p.muted
						}),
					)
				})
				a.likeButton(tr, 14)
			})
		})

		// Center transport + scrubber
		ui.Column().Style(s.Grow(2), s.MinWidth(188), s.Gap(4), s.Align(s.Stretch)).Children(func() {
			a.transport(34)
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return clock(a.ps.pos.Get()) }).Style(
					s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(p.faint), s.MinWidth(34), s.TextAlign(s.End), s.SingleLine(true), s.NoShrink(true),
				)
				a.scrubber(&a.mainScrub, p.trackBg, p.accent, 12).Key("main-scrub").Style(s.Grow(1))
				ui.Text(func() string { return clock(a.ps.dur.Get()) }).Style(
					s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(p.faint), s.MinWidth(34), s.SingleLine(true), s.NoShrink(true),
				)
			})
		})

		// Right: lyrics + volume
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
			iconButtonDyn(
				func() *ui.SVG { return iconLyrics },
				14.5,
				func() s.Color {
					if a.showLyrics.Get() {
						return p.accent
					}
					return p.muted
				},
				func() string { return "歌词与封面" },
			).Key("toggle-lyrics").Tooltip("歌词与封面 (⌘L)").Style(s.Width(28), s.Height(28)).OnClick(func() {
				a.showLyrics.Set(!a.showLyrics.Peek())
			})
			a.volumeControl(64)
		})
	})
}

func (a *app) openCreatePlaylist(trackID string) {
	a.plDialogID = ""
	a.plDialogAdd = trackID
	a.plDialogName.Set("")
	a.plDialogOpen.Set(true)
}

func (a *app) openRenamePlaylist(pl music.Playlist) {
	a.plDialogID = pl.ID
	a.plDialogAdd = ""
	a.plDialogName.Set(pl.Name)
	a.plDialogOpen.Set(true)
}

func (a *app) openDeletePlaylist(pl music.Playlist) {
	a.delDialogID = pl.ID
	a.delDialogName = pl.Name
	a.delDialogOpen.Set(true)
}

func (a *app) playlistDialog() {
	p := a.pal
	ui.DialogBase(a.plDialogOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.32)), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), ui.Animate(transFade))
		panel.Key("pl-dialog").Style(
			s.Width(320), s.Padding(24), s.Radius(12), s.Gap(12),
			s.Background(p.panel), s.BorderWidth(1), s.BorderColor(p.hairline),
			s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: -4, Color: p.floatShade}),
			s.Enter(s.Opacity(0), s.Scale(0.98)),
			s.Exit(s.Opacity(0), s.Scale(0.98)),
			ui.Animate(transDialog),
		)
		title := "新建播放列表"
		if a.plDialogID != "" {
			title = "重命名播放列表"
		}
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(600))

		submit := func() {
			name := strings.TrimSpace(a.plDialogName.Peek())
			if name == "" {
				return
			}
			if a.plDialogID == "" {
				if pl, err := a.local.CreatePlaylist(name); err == nil {
					if a.plDialogAdd != "" {
						_ = a.local.AddToPlaylist(pl.ID, a.plDialogAdd)
						a.showToast("已创建「" + pl.Name + "」并添加歌曲")
					} else {
						a.route.Set(navRoute{kind: navPlaylist, id: pl.ID})
					}
					bump(a.libRev)
				}
			} else {
				_ = a.local.RenamePlaylist(a.plDialogID, name)
				bump(a.libRev)
			}
			a.plDialogOpen.Set(false)
		}

		in := ui.TextInput(a.plDialogName).OnSubmit(submit)
		in.Placeholder("例如：白噪音、夜跑…").AutoFocus().Style(s.Width(s.Fill), s.FontSize(13))
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			pillButton(nil, "取消", p.surface, p.text).OnClick(func() { a.plDialogOpen.Set(false) })
			pillButton(nil, "确定", p.accent, p.onAccent).Style(s.BorderWidth(0)).OnClick(submit)
		})
	})
}

func (a *app) deleteDialog() {
	p := a.pal
	ui.DialogBase(a.delDialogOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.32)), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), ui.Animate(transFade))
		panel.Key("del-dialog").Style(
			s.Width(320), s.Padding(24), s.Radius(12), s.Gap(12),
			s.Background(p.panel), s.BorderWidth(1), s.BorderColor(p.hairline),
			s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: -4, Color: p.floatShade}),
			s.Enter(s.Opacity(0), s.Scale(0.98)),
			s.Exit(s.Opacity(0), s.Scale(0.98)),
			ui.Animate(transDialog),
		)
		ui.Text("删除播放列表").Style(s.FontSize(15), s.FontWeight(600))
		ui.Text("确定要删除「"+a.delDialogName+"」吗？这不会删除本地音频文件。").Style(
			s.FontSize(12.5), s.TextColor(p.muted), s.LineHeight(1.5),
		)
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			pillButton(nil, "取消", p.surface, p.text).OnClick(func() { a.delDialogOpen.Set(false) })
			pillButton(nil, "删除", p.danger, p.onAccent).Style(s.BorderWidth(0)).OnClick(func() {
				id := a.delDialogID
				_ = a.local.DeletePlaylist(id)
				if r := a.route.Peek(); r.kind == navPlaylist && r.id == id {
					a.route.Set(navRoute{kind: navAll})
				}
				bump(a.libRev)
				a.delDialogOpen.Set(false)
			})
		})
	})
}

func (a *app) rmFolderDialog() {
	p := a.pal
	ui.DialogBase(a.rmFolderDialogOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.32)), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), ui.Animate(transFade))
		panel.Key("rm-folder-dialog").Style(
			s.Width(320), s.Padding(24), s.Radius(12), s.Gap(12),
			s.Background(p.panel), s.BorderWidth(1), s.BorderColor(p.hairline),
			s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: -4, Color: p.floatShade}),
			s.Enter(s.Opacity(0), s.Scale(0.98)),
			s.Exit(s.Opacity(0), s.Scale(0.98)),
			ui.Animate(transDialog),
		)
		ui.Text("移除音乐文件夹").Style(s.FontSize(15), s.FontWeight(600))
		ui.Text("确定要从曲库移除「"+filepath.Base(a.rmFolderPath)+"」吗？本地磁盘文件不会被删除。").Style(
			s.FontSize(12.5), s.TextColor(p.muted), s.LineHeight(1.5),
		)
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			pillButton(nil, "取消", p.surface, p.text).OnClick(func() { a.rmFolderDialogOpen.Set(false) })
			pillButton(nil, "移除", p.danger, p.onAccent).Style(s.BorderWidth(0)).OnClick(func() {
				dir := a.rmFolderPath
				a.local.RemoveFolder(dir)
				if r := a.route.Peek(); r.kind == navFolder && r.id == dir {
					a.route.Set(navRoute{kind: navSettings})
				}
				bump(a.libRev)
				a.rmFolderDialogOpen.Set(false)
				a.showToast("已移除文件夹「" + filepath.Base(dir) + "」")
			})
		})
	})
}

func (a *app) openEditMeta(tr music.Track) {
	a.metaDialogID = tr.ID
	a.metaDialogPath = tr.Path
	a.metaTitle.Set(tr.Name)
	a.metaArtist.Set(tr.ArtistNames())
	a.metaAlbum.Set(tr.Album.Name)
	a.metaHasOverride.Set(a.local.HasOverride(tr.ID))
	a.metaDialogOpen.Set(true)
}

func (a *app) metaDialog() {
	p := a.pal
	ui.DialogBase(a.metaDialogOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.32)), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), ui.Animate(transFade))
		panel.Key("meta-dialog").Style(
			s.Width(380), s.Padding(24), s.Radius(12), s.Gap(12),
			s.Background(p.panel), s.BorderWidth(1), s.BorderColor(p.hairline),
			s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: -4, Color: p.floatShade}),
			s.Enter(s.Opacity(0), s.Scale(0.98)),
			s.Exit(s.Opacity(0), s.Scale(0.98)),
			ui.Animate(transDialog),
		)

		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("编辑歌曲信息").Style(s.FontSize(15), s.FontWeight(600))
			if a.metaDialogPath != "" {
				ui.Text(filepath.Base(a.metaDialogPath)).Style(
					s.FontSize(11.5), s.TextColor(p.muted), s.SingleLine(true),
				).TooltipTruncated()
			}
		})

		submit := func() {
			title := strings.TrimSpace(a.metaTitle.Peek())
			if title == "" {
				a.showToast("歌名不能为空")
				return
			}
			updated, err := a.local.UpdateTrackMeta(a.metaDialogID, local.TrackMeta{
				Title:  title,
				Artist: strings.TrimSpace(a.metaArtist.Peek()),
				Album:  strings.TrimSpace(a.metaAlbum.Peek()),
			})
			if err != nil {
				a.showToast("保存失败")
				return
			}
			a.pl.UpdateTrack(updated)
			bump(a.ps.queueRev)
			bump(a.libRev)
			a.metaDialogOpen.Set(false)
			a.showToast("已更新歌曲信息")
		}

		field := func(label, placeholder string, sig *ui.Signal[string], autoFocus bool) {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.Text(label).Style(s.FontSize(11.5), s.FontWeight(500), s.TextColor(p.muted))
				in := ui.TextInput(sig).OnSubmit(submit).Placeholder(placeholder).Style(s.Width(s.Fill), s.FontSize(13))
				if autoFocus {
					in.AutoFocus()
				}
			})
		}

		field("歌名", "输入歌曲名称", a.metaTitle, true)
		field("歌手", "输入歌手名（多位可用 / 或 、 分隔）", a.metaArtist, false)
		field("专辑", "输入专辑名称（可选）", a.metaAlbum, false)

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			if a.metaDialogPath != "" {
				pillButton(nil, "按文件名填充", p.surface, p.muted).Tooltip("从文件名提取歌名与歌手").OnClick(func() {
					m := local.ParseFilenameMeta(a.metaDialogPath)
					a.metaTitle.Set(m.Title)
					if m.Artist != "" {
						a.metaArtist.Set(m.Artist)
					}
				})
			}
			ui.Show(a.metaHasOverride, func() {
				pillButton(nil, "恢复原始信息", p.surface, p.muted).Tooltip("清除自定义信息，恢复文件标签").OnClick(func() {
					if restored, err := a.local.ResetTrackMeta(a.metaDialogID); err == nil {
						a.pl.UpdateTrack(restored)
						bump(a.ps.queueRev)
						bump(a.libRev)
						a.metaDialogOpen.Set(false)
						a.showToast("已恢复文件原始信息")
					}
				})
			})
		})

		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			pillButton(nil, "取消", p.surface, p.text).OnClick(func() { a.metaDialogOpen.Set(false) })
			pillButton(nil, "保存", p.accent, p.onAccent).Style(s.BorderWidth(0)).OnClick(submit)
		})
	})
}
