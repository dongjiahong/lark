package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lark/internal/music"
)

const (
	sidebarW   = 196
	playerBarH = 78
	topStripH  = 42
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

	ui.Watch(a.toast.Get, func(msg, _ string) {
		if msg != "" {
			c.Toast(msg)
			a.toast.Set("")
		}
	})

	// Global keyboard shortcuts
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		a.showLyrics.Set(false)
		a.searchBox.Focus()
	})
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyM, a.switchToMini)
	ui.Shortcut(ui.Cmd, ui.KeyL, func() { a.showLyrics.Set(!a.showLyrics.Peek()) })
	ui.Shortcut(ui.Cmd, ui.KeyRight, func() { a.pl.Next() })
	ui.Shortcut(ui.Cmd, ui.KeyLeft, func() { a.pl.Prev() })
	ui.Shortcut(ui.Cmd, ui.KeyUp, func() { a.stepVolume(0.1) })
	ui.Shortcut(ui.Cmd, ui.KeyDown, func() { a.stepVolume(-0.1) })
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.showLyrics.Peek() {
			a.showLyrics.Set(false)
		}
	})

	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && ev.Key == ui.KeySpace && !a.searchBox.Focused() && !a.plDialogOpen.Peek() {
			a.pl.TogglePlay()
			return true
		}
		return false
	})

	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			// Left sidebar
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
					s.Height(topStripH), s.NoShrink(true), s.Padding(0, 14, 0, 18), s.Align(s.Center), s.Gap(8),
				).DragWindow().Children(func() {
					ui.Text(func() string { return a.currentViewTitle() }).Style(
						s.FontSize(14), s.FontWeight(700), s.SingleLine(true), s.Grow(1),
					)
					ui.Dynamic(func() {
						a.libRev.Get()
						if a.local.Scanning() {
							ui.Text("扫描曲库中…").Style(s.FontSize(11.5), s.TextColor(p.muted))
						}
					})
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
	})

	a.playlistDialog()
	a.deleteDialog()
}

func (a *app) currentViewTitle() string {
	a.libRev.Get()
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
	case navPlaylist:
		if pl, err := a.local.Playlist(r.id); err == nil {
			return fmt.Sprintf("%s (%d)", pl.Name, len(pl.Tracks))
		}
		return "播放列表"
	case navFolder:
		return filepath.Base(r.id)
	case navFolders:
		return "音乐文件夹"
	}
	return "Lark"
}

func (a *app) sidebarView() {
	p := a.pal
	tb := ui.Current().TitleBar()

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Gap(4),
		s.Dynamic(func() s.Attr {
			top := float32(14)
			if tb.Get().Left > 0 {
				top = topStripH + 4
			}
			return s.Padding(top, 10, 10, 10)
		}),
	).DragWindow().Children(func() {
		// Search field
		ui.Row().Style(
			s.Height(30), s.Radius(8), s.Background(p.hover),
			s.BorderWidth(1), s.BorderColor(p.hairline), s.Align(s.Center), s.Margin(0, 0, 6, 0),
		).Children(func() {
			ui.TextInputBase(a.query).
				Placeholder("搜索歌曲 / 歌手…").
				Key("main-search").
				Ref(&a.searchBox).
				Style(s.Grow(1), s.MinWidth(0), s.PaddingStart(28), s.PaddingEnd(8), s.FontSize(12.5))
			ui.Icon(iconSearch).Style(
				s.Width(13), s.Height(13), s.TextColor(p.muted),
				s.Position(s.Absolute), s.Left(8), s.Top(8),
			).IgnoreInput(true)
		})

		// Primary navigation
		a.navButton(iconNote, "全部歌曲", navRoute{kind: navAll})
		a.navButton(iconHeart, "我的最爱", navRoute{kind: navLiked})

		// Playlists section header
		ui.Row().Style(s.Align(s.Center), s.Margin(12, 2, 2, 6)).Children(func() {
			ui.Text("播放列表").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(p.faint), s.Grow(1))
			iconButton(iconPlus, 13, p.muted, "新建播放列表").Key("new-pl").Style(s.Width(24), s.Height(24)).OnClick(func() {
				a.openCreatePlaylist("")
			})
		})

		// Scrollable custom playlists
		ui.ScrollView().Key("side-pls").Style(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Dynamic(func() {
				a.libRev.Get()
				pls := a.local.Playlists()
				if len(pls) == 0 {
					ui.Text("点击 + 创建歌单").Style(s.FontSize(11.5), s.TextColor(p.faint), s.Padding(6, 8))
					return
				}
				for _, pl := range pls {
					pl := pl
					r := navRoute{kind: navPlaylist, id: pl.ID}
					b := a.navButton(iconPlaylist, pl.Name, r)
					b.ContextMenu(func(m *ui.Menu) {
						m.Item("重命名…").OnClick(func() { a.openRenamePlaylist(pl) })
						m.Separator()
						m.Item("删除播放列表…").OnClick(func() { a.openDeletePlaylist(pl) })
					})
				}
			})
		})

		// Footer: Folders + Appearance toggle
		ui.Box().Style(s.Height(1), s.Background(p.hairline), s.Margin(4, 0))
		ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			a.navButton(iconFolder, "音乐文件夹", navRoute{kind: navFolders}).Style(s.Grow(1))
			iconButtonDyn(
				func() *ui.SVG {
					a.settingsRev.Get()
					if a.settings.Appearance == "dark" {
						return iconMoon
					}
					return iconSun
				},
				14,
				func() s.Color { return p.muted },
				func() string { return "切换浅色/深色外观" },
			).Key("theme-toggle").OnClick(func() {
				switch a.settings.Appearance {
				case "system":
					a.settings.Appearance = "dark"
				case "dark":
					a.settings.Appearance = "light"
				default:
					a.settings.Appearance = "system"
				}
				a.settings.save()
				a.settings.applyAppearance()
				bump(a.settingsRev)
			})
		})
	})
}

func (a *app) navButton(icon *ui.SVG, label string, target navRoute) ui.Element {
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
	).FocusRing(false).Label(label)
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(func() s.Color {
			if selected.Get() {
				return p.accent
			}
			return p.muted
		}))
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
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
			a.trackListView(tracks, "", "没有匹配的本地歌曲")
			return
		}

		switch r.kind {
		case navFolders:
			a.foldersView()
		case navAll:
			if len(a.local.Folders()) == 0 {
				a.emptyLibraryView()
				return
			}
			a.trackListView(a.local.AllTracks(), "", "当前文件夹中没有可播放的音频文件")
		case navLiked:
			a.trackListView(a.local.LikedTracks(), "", "还没有喜欢的歌曲，点一下红心即可收藏")
		case navPlaylist:
			pl, err := a.local.Playlist(r.id)
			if err != nil {
				a.emptyHintView("播放列表不存在")
				return
			}
			a.trackListView(pl.Tracks, pl.ID, "这个播放列表还是空的，在任意歌曲上右键即可加入")
		case navFolder:
			a.trackListView(a.local.TracksInFolder(r.id), "", "该文件夹下暂无音频文件")
		}
	})
}

func (a *app) emptyLibraryView() {
	p := a.pal
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(24),
	).Children(func() {
		ui.Box().Style(
			s.Width(56), s.Height(56), s.Radius(16), s.Background(p.hover), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(iconFolder).Style(s.Width(26), s.Height(26), s.TextColor(p.muted))
		})
		ui.Text("添加你的本地音乐文件夹").Style(s.FontSize(17), s.FontWeight(700))
		ui.Text("支持多文件夹加载 MP3、FLAC、M4A、AAC、OGG、WAV，自动读取封面与 .lrc 歌词").Style(
			s.FontSize(12.5), s.TextColor(p.muted), s.TextAlign(s.Center), s.MaxWidth(360),
		)
		pillButton(iconPlus, "选择文件夹", p.accent, p.onAccent).Key("empty-add-folder").Style(s.Margin(6, 0, 0, 0)).OnClick(a.addMusicFolders)
	})
}

func (a *app) emptyHintView(msg string) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
		ui.Text(msg).Style(s.FontSize(13), s.TextColor(a.pal.muted))
	})
}

func (a *app) foldersView() {
	p := a.pal
	folders := a.local.Folders()
	ui.ScrollView().Key("folders-view").Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 18, 20, 18), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			pillButton(iconPlus, "添加文件夹", p.accent, p.onAccent).Key("add-folder").OnClick(a.addMusicFolders)
			pillButton(iconRefresh, "重新扫描", p.subtle, p.text).Key("rescan").OnClick(func() { a.local.Rescan() })
			ui.Spacer()
			ui.Textf("共 %d 首本地音频", a.local.TrackCount()).Style(s.FontSize(12), s.TextColor(p.muted))
		})
		if len(folders) == 0 {
			ui.Text("尚未添加任何音乐文件夹").Style(s.FontSize(13), s.TextColor(p.muted), s.Padding(16, 4))
			return
		}
		for _, dir := range folders {
			dir := dir
			count := len(a.local.TracksInFolder(dir))
			row := ui.Row().Key(dir).Style(
				s.Padding(10, 12), s.Radius(10), s.Background(p.hover), s.Align(s.Center), s.Gap(10),
			)
			row.Children(func() {
				ui.Icon(iconFolder).Style(s.Width(18), s.Height(18), s.TextColor(p.accent))
				info := ui.ButtonBase().Style(
					s.Grow(1), s.MinWidth(0), s.Direction(s.Vertical), s.Align(s.Start), s.Gap(2),
				).FocusRing(false)
				info.Children(func() {
					ui.Text(filepath.Base(dir)).Style(s.FontSize(13.5), s.FontWeight(600), s.SingleLine(true))
					ui.Text(fmt.Sprintf("%s · %d 首", dir, count)).Style(s.FontSize(11.5), s.TextColor(p.muted), s.SingleLine(true))
				})
				info.OnClick(func() { a.route.Set(navRoute{kind: navFolder, id: dir}) })

				iconButton(iconTrash, 14, p.muted, "移除文件夹").Key("rm-"+dir).OnClick(func() {
					a.local.RemoveFolder(dir)
					bump(a.libRev)
				})
			})
		}
	})
}

func (a *app) trackListView(tracks []music.Track, playlistID, emptyMsg string) {
	p := a.pal
	if len(tracks) == 0 {
		a.emptyHintView(emptyMsg)
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Quick action header
		ui.Row().Style(s.Padding(2, 18, 8, 18), s.Gap(8), s.Align(s.Center)).Children(func() {
			pillButton(iconPlay, "播放全部", p.accent, p.onAccent).Key("play-all").OnClick(func() {
				if a.pl.Shuffle() {
					a.pl.ToggleShuffle()
				}
				a.pl.PlayQueue(tracks, 0)
			})
			pillButton(iconShuffle, "随机播放", p.subtle, p.text).Key("shuffle-all").OnClick(func() {
				a.pl.PlayShuffled(tracks)
			})
		})

		l := ui.List(tracks, func(t music.Track) string { return t.ID }, func(t music.Track, row ui.ListRow) {
			a.trackRowView(tracks, row.Index(), playlistID)
		}).Style(s.Grow(1), s.Padding(0, 12, 12, 12))
		l.Key(fmt.Sprintf("list-%d-%s-%d", a.route.Peek().kind, playlistID, len(tracks))).TrackScroll(a.listScroll)
	})
}

func (a *app) trackRowView(tracks []music.Track, i int, playlistID string) {
	p := a.pal
	tr := tracks[i]
	isCur := ui.NewMemo(func() bool { return sameTrack(a.ps.track.Get(), &tr) })

	row := ui.ButtonBase().Key(tr.ID).Style(
		s.Height(48), s.Padding(0, 10), s.Gap(10), s.Radius(8), s.Align(s.Center),
		s.Background(func() s.Color {
			if isCur.Get() {
				return p.accent.Alpha(0.11)
			}
			return s.Transparent
		}),
		s.Hover(s.Background(p.hover)),
	).FocusRing(false).Label(tr.Name).ContextMenu(a.trackContextMenu(&tr, playlistID))

	row.Children(func() {
		ui.Textf("%d", i+1).Style(
			s.Width(24), s.FontSize(12), s.FontFeatures("tnum"), s.TextAlign(s.End),
			s.TextColor(func() s.Color {
				if isCur.Get() {
					return p.accent
				}
				return p.faint
			}),
		)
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
			)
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
		a.likeButton(&tr, 14)
		ui.Text(clock(tr.Length())).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(p.faint), s.MinWidth(44), s.TextAlign(s.End), s.SingleLine(true), s.NoShrink(true))
	})
	row.OnClick(func() {
		a.pl.PlayTrack(tracks, i)
	})
}

func (a *app) trackContextMenu(tr *music.Track, currentPlaylistID string) func(m *ui.Menu) {
	t := *tr
	return func(m *ui.Menu) {
		likeLabel := "加入我的最爱"
		if a.local.IsLiked(t.ID) {
			likeLabel = "取消喜欢"
		}
		m.Item(likeLabel).OnClick(func() {
			a.local.ToggleLike(t.ID)
			bump(a.libRev)
		})
		m.Separator()
		for _, pl := range a.local.Playlists() {
			pl := pl
			m.Item("添加到「" + pl.Name + "」").OnClick(func() {
				if err := a.local.AddToPlaylist(pl.ID, t.ID); err == nil {
					a.toast.Set("已添加到「" + pl.Name + "」")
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
		if t.Path != "" {
			m.Separator()
			m.Item("在访达中显示文件").OnClick(func() {
				mygo.Shell.OpenPath(filepath.Dir(t.Path))
			})
		}
	}
}

func (a *app) likeButton(tr *music.Track, size float32) ui.Element {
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
		func() string { return "喜欢" },
	)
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
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12, 24, 16, 24), s.Gap(24), s.Align(s.Stretch)).Children(func() {
		// Left: Cover + track info
		ui.Column().Style(s.Width(210), s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center), s.Gap(12)).Children(func() {
			a.cover(tr.Album.ImageURL, 420, 188, 14).Style(
				s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 28, Spread: -6, Color: p.cardShade}),
			)
			ui.Column().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
				ui.Text(tr.Name).Style(s.FontSize(15), s.FontWeight(700), s.TextAlign(s.Center), s.MaxLines(2))
				if ar := tr.ArtistNames(); ar != "" {
					ui.Text(ar).Style(s.FontSize(12.5), s.TextColor(p.muted), s.SingleLine(true))
				}
				if tr.Album.Name != "" {
					ui.Text(tr.Album.Name).Style(s.FontSize(11.5), s.TextColor(p.faint), s.SingleLine(true))
				}
			})
		})

		// Right: Synced clickable lyrics
		ui.ScrollView().Key("lyrics-scroll-"+tr.ID).TrackScroll(a.lyricScroll).Style(
			s.Grow(1), s.Padding(24, 8, 48, 8), s.Gap(8),
		).Children(func() {
			ui.Dynamic(func() {
				a.ps.lyricsRev.Get()
				lines, loaded := a.pl.Lyrics()
				if !loaded {
					ui.Text("正在读取歌词…").Style(s.FontSize(13), s.TextColor(p.muted))
					return
				}
				if len(lines) == 0 {
					ui.Text("暂无同步歌词（支持同目录 .lrc 或内嵌 LRC 标签）").Style(s.FontSize(13), s.TextColor(p.muted))
					return
				}
				curIdx := a.ps.lyricIdx.Get()
				for i, line := range lines {
					line := line
					active := i == curIdx
					btn := ui.ButtonBase().Key(fmt.Sprintf("lrc-%d", i)).Style(
						s.Padding(6, 10), s.Radius(8), s.Justify(s.Start),
						s.Hover(s.Background(p.hover)),
					).FocusRing(false)
					btn.Children(func() {
						ui.Column().Style(s.Gap(2)).Children(func() {
							color := p.muted
							weight := 400
							sz := float32(14.5)
							if active {
								color = p.accent
								weight = 700
								sz = 16
							}
							ui.Text(line.Text).Style(s.FontSize(sz), s.FontWeight(weight), s.TextColor(color), s.LineHeight(1.4))
							if line.Translation != "" {
								ui.Text(line.Translation).Style(s.FontSize(12), s.TextColor(p.faint))
							}
						})
					})
					btn.OnClick(func() { a.pl.Seek(line.At) })
				}
			})
		})
	})
}

func (a *app) bottomBar() {
	p := a.pal
	ui.Row().Style(
		s.Height(playerBarH), s.NoShrink(true), s.Padding(0, 16), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		// Current track info (click cover to toggle lyrics)
		ui.Row().Style(s.Width(190), s.NoShrink(true), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
				if tr == nil {
					a.cover("", 80, 42, 7)
					ui.Text("未在播放").Style(s.FontSize(12.5), s.TextColor(p.muted))
					return
				}
				covBtn := ui.ButtonBase().Key("bar-cov").FocusRing(false).Label("查看歌词").OnClick(func() {
					a.showLyrics.Set(!a.showLyrics.Peek())
				})
				covBtn.Children(func() { a.cover(tr.Album.ImageURL, 96, 42, 7) })

				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(tr.Name).Style(s.FontSize(13), s.FontWeight(600), s.SingleLine(true))
					sub := tr.ArtistNames()
					if errMsg := a.ps.err.Get(); errMsg != "" {
						sub = errMsg
					}
					ui.Text(sub).Style(s.FontSize(11.5), s.TextColor(p.muted), s.SingleLine(true))
				})
				a.likeButton(tr, 14)
			})
		})

		// Center transport + scrubber
		ui.Column().Style(s.Grow(1), s.MinWidth(220), s.Gap(4), s.Align(s.Stretch)).Children(func() {
			a.transport(34)
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return clock(a.ps.pos.Get()) }).Style(
					s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(p.faint), s.MinWidth(38), s.TextAlign(s.End), s.SingleLine(true), s.NoShrink(true),
				)
				a.scrubber(&a.mainScrub, p.trackBg, p.accent, 12).Key("main-scrub").Style(s.Grow(1))
				ui.Text(func() string { return clock(a.ps.dur.Get()) }).Style(
					s.FontSize(10.5), s.FontFeatures("tnum"), s.TextColor(p.faint), s.MinWidth(38), s.SingleLine(true), s.NoShrink(true),
				)
			})
		})

		// Right: lyrics toggle + volume
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
			iconButtonDyn(
				func() *ui.SVG { return iconLyrics },
				15,
				func() s.Color {
					if a.showLyrics.Get() {
						return p.accent
					}
					return p.muted
				},
				func() string { return "歌词与封面" },
			).Key("toggle-lyrics").OnClick(func() {
				a.showLyrics.Set(!a.showLyrics.Peek())
			})
			a.volumeControl(72)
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
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.35)))
		panel.Key("pl-dialog").Style(
			s.Width(320), s.Padding(20), s.Radius(14), s.Gap(12),
			s.Background(p.bg), s.BorderWidth(1), s.BorderColor(p.hairline),
			s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 48, Spread: -10, Color: s.RGBA(0, 0, 0, 0.35)}),
		)
		title := "新建播放列表"
		if a.plDialogID != "" {
			title = "重命名播放列表"
		}
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(700))

		submit := func() {
			name := strings.TrimSpace(a.plDialogName.Peek())
			if name == "" {
				return
			}
			if a.plDialogID == "" {
				if pl, err := a.local.CreatePlaylist(name); err == nil {
					if a.plDialogAdd != "" {
						_ = a.local.AddToPlaylist(pl.ID, a.plDialogAdd)
						a.toast.Set("已创建「" + pl.Name + "」并添加歌曲")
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
		in.Placeholder("例如：白噪音、夜跑…").AutoFocus().Style(s.Width(s.Fill), s.FontSize(13.5))
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			pillButton(nil, "取消", p.subtle, p.text).OnClick(func() { a.plDialogOpen.Set(false) })
			pillButton(nil, "确定", p.accent, p.onAccent).OnClick(submit)
		})
	})
}

func (a *app) deleteDialog() {
	p := a.pal
	ui.DialogBase(a.delDialogOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.35)))
		panel.Key("del-dialog").Style(
			s.Width(320), s.Padding(20), s.Radius(14), s.Gap(10),
			s.Background(p.bg), s.BorderWidth(1), s.BorderColor(p.hairline),
			s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 48, Spread: -10, Color: s.RGBA(0, 0, 0, 0.35)}),
		)
		ui.Text("删除播放列表").Style(s.FontSize(15), s.FontWeight(700))
		ui.Text("确定要删除「" + a.delDialogName + "」吗？这不会删除本地音频文件。").Style(
			s.FontSize(12.5), s.TextColor(p.muted), s.LineHeight(1.45),
		)
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(6, 0, 0, 0)).Children(func() {
			pillButton(nil, "取消", p.subtle, p.text).OnClick(func() { a.delDialogOpen.Set(false) })
			pillButton(nil, "删除", p.accent, p.onAccent).OnClick(func() {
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
