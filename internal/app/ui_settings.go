package app

import (
	"fmt"
	"path/filepath"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type segOption struct {
	value string
	label string
	icon  *ui.SVG
}

func (a *app) settingsView() {
	p := a.pal

	ui.ScrollView().Key("settings-view").Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(12, 24, 32, 24),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(640), s.Gap(24)).Children(func() {
			// 1. 外观
			a.settingsSection("外观", func() {
				a.settingsRow("主题模式", "切换应用浅色、深色或跟随系统外观", func() {
					a.segmentedControl(
						"set-appearance",
						[]segOption{
							{value: "system", label: "跟随系统", icon: iconMonitor},
							{value: "dark", label: "深色", icon: iconMoon},
							{value: "light", label: "浅色", icon: iconSun},
						},
						func() string {
							a.settingsRev.Get()
							return a.settings.Appearance
						},
						func(v string) {
							if a.settings.Appearance == v {
								return
							}
							a.settings.Appearance = v
							a.settings.save()
							a.settings.applyAppearance()
							bump(a.settingsRev)
							a.showToast("外观已切换为「" + appearanceLabel(v) + "」")
						},
					)
				})
			})

			// 2. 状态栏与图标
			a.settingsSection("状态栏与图标", func() {
				a.settingsRow(
					"状态栏播放控制",
					"在顶部状态栏直接显示上一首、播放/暂停、下一首按钮，随时一键控制",
					func() {
						a.toggleSwitch(
							"set-menubar-ctrl",
							"状态栏播放控制",
							func() bool {
								a.settingsRev.Get()
								return a.settings.MenuBarControls
							},
							func(on bool) {
								a.settings.MenuBarControls = on
								a.settings.save()
								bump(a.settingsRev)
								a.syncMenuBarControls()
								if on {
									a.showToast("已开启状态栏播放控制")
								} else {
									a.showToast("已关闭状态栏播放控制")
								}
							},
						)
					},
				)

				if runtime.GOOS == "darwin" {
					ui.Box().Style(s.Height(1), s.Background(p.hairline))
					a.settingsRow(
						"应用图标位置",
						"选择「仅状态栏」时，关闭主窗口后自动隐藏 Dock 图标",
						func() {
							a.segmentedControl(
								"set-app-icon",
								[]segOption{
									{value: "dock-and-menubar", label: "Dock 与状态栏"},
									{value: "menubar", label: "仅状态栏"},
								},
								func() string {
									a.settingsRev.Get()
									return a.settings.AppIcon
								},
								func(v string) {
									if a.settings.AppIcon == v {
										return
									}
									a.settings.AppIcon = v
									a.settings.save()
									bump(a.settingsRev)
									a.syncDock()
									a.refreshTrayMenu()
									if v == "menubar" {
										a.showToast("已设为仅在状态栏显示")
									} else {
										a.showToast("已设为同时显示 Dock 图标")
									}
								},
							)
						},
					)
				}
			})

			// 3. 播放与音效
			a.settingsSection("播放与音效", func() {
				a.settingsRow(
					"音量均衡（ReplayGain）",
					"自动平衡不同曲目间的响度差异，避免切歌时音量突变",
					func() {
						a.toggleSwitch(
							"set-normalize",
							"音量均衡",
							func() bool {
								a.settingsRev.Get()
								return a.settings.Normalize
							},
							func(on bool) {
								a.settings.Normalize = on
								a.settings.save()
								bump(a.settingsRev)
								a.pl.SetVolume(a.volume.Peek())
								if on {
									a.showToast("已开启音量均衡")
								} else {
									a.showToast("已关闭音量均衡")
								}
							},
						)
					},
				)

				ui.Box().Style(s.Height(1), s.Background(p.hairline))
				a.settingsRow(
					"睡眠定时",
					"定时结束后自动暂停当前播放",
					func() {
						a.segmentedControl(
							"set-sleep",
							[]segOption{
								{value: "0", label: "关闭"},
								{value: "15", label: "15 分钟"},
								{value: "30", label: "30 分钟"},
								{value: "60", label: "60 分钟"},
							},
							func() string {
								return fmt.Sprintf("%d", a.sleepMins.Get())
							},
							func(v string) {
								mins := 0
								switch v {
								case "15":
									mins = 15
								case "30":
									mins = 30
								case "60":
									mins = 60
								}
								a.setSleepTimer(mins)
							},
						)
					},
				)
			})

			// 4. 曲库（直接内嵌本地音乐文件夹管理）
			a.settingsSection("曲库", func() {
				a.settingsRow(
					"本地音乐文件夹",
					func() string {
						a.libRev.Get()
						return fmt.Sprintf("已添加 %d 个文件夹 · 共 %d 首音频", len(a.local.Folders()), a.local.TrackCount())
					},
					func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							pillButton(iconRefresh, "重新扫描", p.bg, p.text).Key("set-rescan").OnClick(func() {
								a.local.Rescan()
								a.showToast("正在重新扫描曲库…")
							})
							pillButton(iconPlus, "添加文件夹", p.accent, p.onAccent).Key("set-add-folder").Style(s.BorderWidth(0)).OnClick(a.addMusicFolders)
						})
					},
				)

				ui.Dynamic(func() {
					a.libRev.Get()
					folders := a.local.Folders()
					if len(folders) == 0 {
						ui.Box().Style(s.Height(1), s.Background(p.hairline))
						ui.Box().Style(s.Padding(12, 16)).Children(func() {
							ui.Text("尚未添加任何音乐文件夹").Style(s.FontSize(12), s.TextColor(p.muted))
						})
						return
					}
					for _, dir := range folders {
						dir := dir
						count := len(a.local.TracksInFolder(dir))
						ui.Box().Style(s.Height(1), s.Background(p.hairline))
						ui.Row().Key("set-dir-"+dir).Style(
							s.Padding(12, 16), s.Align(s.Center), s.Gap(12),
						).Children(func() {
							ui.Icon(iconFolder).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(p.accent))
							info := ui.ButtonBase().Style(
								s.Grow(1), s.MinWidth(0), s.Direction(s.Vertical), s.Align(s.Start), s.Gap(2),
							).FocusRing(false)
							info.Children(func() {
								ui.Text(filepath.Base(dir)).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true)).TooltipTruncated()
								ui.Text(fmt.Sprintf("%s · %d 首", dir, count)).Style(s.FontSize(11.5), s.FontFeatures("tnum"), s.TextColor(p.muted), s.SingleLine(true)).TooltipTruncated()
							})
							info.OnClick(func() { a.route.Set(navRoute{kind: navFolder, id: dir}) })

							iconButton(iconTrash, 14, p.muted, "移除文件夹").Key("set-rm-" + dir).Tooltip("移除文件夹").OnClick(func() {
								a.rmFolderPath = dir
								a.rmFolderDialogOpen.Set(true)
							})
						})
					}
				})
			})
		})
	})
}

func (a *app) settingsSection(title string, body func()) {
	p := a.pal
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(title).Style(
			s.FontSize(11.5), s.FontWeight(500), s.TextColor(p.faint),
			s.Padding(0, 4),
		)
		ui.Column().Style(
			s.Width(s.Fill),
			s.Radius(12),
			s.Background(p.surface),
			s.BorderWidth(1),
			s.BorderColor(p.hairline),
		).Children(body)
	})
}

func (a *app) settingsRow(title string, desc any, control func()) {
	p := a.pal
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(12, 16),
		s.Gap(16),
		s.Align(s.Center),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(p.text))
			switch d := desc.(type) {
			case string:
				if d != "" {
					ui.Text(d).Style(s.FontSize(11.5), s.TextColor(p.muted), s.LineHeight(1.5))
				}
			case func() string:
				ui.Text(d).Style(s.FontSize(11.5), s.FontFeatures("tnum"), s.TextColor(p.muted), s.LineHeight(1.5))
			}
		})
		ui.Box().Style(s.NoShrink(true)).Children(control)
	})
}

func (a *app) toggleSwitch(key, label string, on func() bool, onToggle func(bool)) ui.Element {
	p := a.pal
	active := ui.NewMemo(on)

	btn := ui.ButtonBase().Key(key).Style(
		s.Width(38), s.Height(22), s.Radius(999), s.Padding(2),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			if active.Get() {
				return s.Justify(s.End)
			}
			return s.Justify(s.Start)
		}),
		s.Background(func() s.Color {
			if active.Get() {
				return p.accent
			}
			return p.trackBg
		}),
		s.Hover(s.Opacity(0.92)),
		s.Pressed(s.Scale(0.96)),
		ui.Animate(transFast),
	).FocusRing(false).Label(label)

	btn.Children(func() {
		ui.Box().Style(
			s.Width(18), s.Height(18), s.Radius(999),
			s.Background(s.Hex("#FAFAFA")),
			s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: p.cardShade}),
		)
	})

	btn.OnClick(func() {
		onToggle(!active.Peek())
	})
	return btn
}

func (a *app) segmentedControl(key string, options []segOption, current func() string, onSelect func(string)) {
	p := a.pal
	cur := ui.NewMemo(current)

	ui.Row().Key(key).Style(
		s.Height(32), s.Padding(2), s.Radius(8), s.Gap(2),
		s.Background(p.bg), s.Align(s.Stretch),
		s.BorderWidth(1), s.BorderColor(p.hairline),
	).Children(func() {
		for _, opt := range options {
			opt := opt
			selected := ui.NewMemo(func() bool { return cur.Get() == opt.value })
			btn := ui.ButtonBase().Key(key+"-"+opt.value).Style(
				s.Padding(0, 10), s.Radius(6), s.Gap(4),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(func() s.Color {
					if selected.Get() {
						return p.surface
					}
					return s.Transparent
				}),
				s.Dynamic(func() s.Attr {
					if selected.Get() {
						return s.BorderWidth(1)
					}
					return s.BorderWidth(0)
				}),
				s.BorderColor(p.hairline),
				s.Hover(s.Opacity(0.92)),
				s.Pressed(s.Scale(0.98)),
				ui.Animate(transFast),
			).FocusRing(false).Label(opt.label)

			btn.Children(func() {
				if opt.icon != nil {
					ui.Icon(opt.icon).Style(
						s.Width(12), s.Height(12), s.NoShrink(true),
						s.TextColor(func() s.Color {
							if selected.Get() {
								return p.accent
							}
							return p.muted
						}),
					)
				}
				ui.Text(opt.label).Style(
					s.FontSize(12),
					s.FontWeight(func() s.Weight {
						if selected.Get() {
							return 500
						}
						return 400
					}),
					s.SingleLine(true),
					s.TextColor(func() s.Color {
						if selected.Get() {
							return p.text
						}
						return p.muted
					}),
				)
			})
			btn.OnClick(func() { onSelect(opt.value) })
		}
	})
}
