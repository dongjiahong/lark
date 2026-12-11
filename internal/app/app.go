package app

import (
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lark/internal/local"
	"lark/internal/lyrics"
	"lark/internal/music"
	"lark/internal/player"
)

func bump(s *ui.Signal[int]) {
	if s != nil {
		s.Set(s.Peek() + 1)
	}
}

type playerState struct {
	track     *ui.Signal[*music.Track]
	playing   *ui.Signal[bool]
	loading   *ui.Signal[bool]
	ready     *ui.Signal[bool]
	err       *ui.Signal[string]
	shuffle   *ui.Signal[bool]
	repeat    *ui.Signal[player.RepeatMode]
	lyricsRev *ui.Signal[int]
	lyricIdx  *ui.Signal[int] // only changes when the active lyric line changes
	queueRev  *ui.Signal[int]
	seekRev   *ui.Signal[int]
	pos       *ui.Signal[time.Duration]
	dur       *ui.Signal[time.Duration]

	lastLyricsLen    int
	lastLyricsLoaded bool
	lastLyricsPtr    *lyrics.Line
	lastQueueLen     int
	lastOrderLen     int
	lastAt           int
	lastQueuePtr     *music.Track
	lastOrderPtr     *int
	lastShuffle      bool
	lastSeekRev      int
}

func newPlayerState() playerState {
	return playerState{
		track: ui.NewSignalFunc[*music.Track](nil, func(a, b *music.Track) bool {
			return (a == nil && b == nil) || (a != nil && b != nil && a.ID == b.ID)
		}),
		playing:   ui.NewSignal(false),
		loading:   ui.NewSignal(false),
		ready:     ui.NewSignal(false),
		err:       ui.NewSignal(""),
		shuffle:   ui.NewSignal(false),
		repeat:    ui.NewSignal(player.RepeatOff),
		lyricsRev: ui.NewSignal(0),
		lyricIdx:  ui.NewSignal(-1),
		queueRev:  ui.NewSignal(0),
		seekRev:   ui.NewSignal(0),
		pos:       ui.NewSignal(time.Duration(0)),
		dur:       ui.NewSignal(time.Duration(0)),
		lastAt:    -1,
	}
}

func (a *app) syncLyricIndex(pos time.Duration) {
	lines, _ := a.pl.Lyrics()
	idx := -1
	if len(lines) > 0 {
		idx = lyrics.Index(lines, pos)
	}
	if a.ps.lyricIdx.Peek() != idx {
		a.ps.lyricIdx.Set(idx)
	}
}

func (a *app) syncPlayer() {
	pl := a.pl
	if pl == nil || a.ps.track == nil {
		return
	}
	ps := &a.ps
	prevTrack := ps.track.Peek()
	prevPos := ps.pos.Peek()
	tr := pl.Current()
	ps.track.Set(tr)
	ps.playing.Set(pl.Playing())
	ps.loading.Set(pl.Loading())
	ps.ready.Set(pl.Ready())
	ps.err.Set(pl.Err())
	ps.shuffle.Set(pl.Shuffle())
	ps.repeat.Set(pl.Repeat())
	pos := pl.Position()
	ps.pos.Set(pos)
	ps.dur.Set(pl.Duration())
	seekGen := pl.SeekRev()
	if pos != prevPos || seekGen != ps.lastSeekRev || !sameTrack(prevTrack, tr) {
		ps.lastSeekRev = seekGen
		bump(ps.seekRev)
	}

	lines, loaded := pl.Lyrics()
	var lptr *lyrics.Line
	if len(lines) > 0 {
		lptr = &lines[0]
	}
	if len(lines) != ps.lastLyricsLen || loaded != ps.lastLyricsLoaded || lptr != ps.lastLyricsPtr {
		ps.lastLyricsLen, ps.lastLyricsLoaded, ps.lastLyricsPtr = len(lines), loaded, lptr
		bump(ps.lyricsRev)
	}
	a.syncLyricIndex(pos)

	q := pl.Queue()
	order, at := pl.PlayOrder()
	var qptr *music.Track
	if len(q) > 0 {
		qptr = &q[0]
	}
	var optr *int
	if len(order) > 0 {
		optr = &order[0]
	}
	if len(q) != ps.lastQueueLen || len(order) != ps.lastOrderLen || at != ps.lastAt || qptr != ps.lastQueuePtr || optr != ps.lastOrderPtr || pl.Shuffle() != ps.lastShuffle {
		ps.lastQueueLen, ps.lastOrderLen, ps.lastAt = len(q), len(order), at
		ps.lastQueuePtr, ps.lastOrderPtr, ps.lastShuffle = qptr, optr, pl.Shuffle()
		bump(ps.queueRev)
	}
}

func sameTrack(x, y *music.Track) bool {
	return x != nil && y != nil && x.ID == y.ID
}

type navKind int

const (
	navAll navKind = iota
	navLiked
	navPlaylist
	navFolder
	navFolders
)

type navRoute struct {
	kind navKind
	id   string
}

type app struct {
	win     *mygo.Window
	popWin  *mygo.Window
	tray    *mygo.Tray
	art     *artCache
	local   *local.Source
	pl      *player.Player
	ps      playerState
	pal     palette

	settings    settings
	settingsRev *ui.Signal[int]
	libRev      *ui.Signal[int]
	route       *ui.Signal[navRoute]
	query       *ui.Signal[string]
	showLyrics  *ui.Signal[bool]
	popTab    *ui.Signal[int] // 0: queue, 1: playlists
	popPinned *ui.Signal[bool]
	popPanel  *ui.Signal[int] // 0: collapsed, 1: volume, 2: lyrics, 3: queue/playlists
	toast     *ui.Signal[string]

	volume    *ui.Signal[float64]
	mutedFrom float64

	mainVisible *ui.Signal[bool]
	popVisible  *ui.Signal[bool]

	mainScrub scrubState
	popScrub  scrubState

	listScroll  *ui.ScrollState
	lyricScroll *ui.ScrollState
	popScroll   *ui.ScrollState

	plDialogOpen *ui.Signal[bool]
	plDialogID   string
	plDialogName *ui.Signal[string]
	plDialogAdd  string

	delDialogOpen *ui.Signal[bool]
	delDialogID   string
	delDialogName string

	searchBox ui.Element
	quitting  bool
}

func newApp() *app {
	a := &app{
		pal:           appPalette,
		ps:            newPlayerState(),
		settingsRev:   ui.NewSignal(0),
		libRev:        ui.NewSignal(0),
		route:         ui.NewSignal(navRoute{kind: navAll}),
		query:         ui.NewSignal(""),
		showLyrics:    ui.NewSignal(false),
		popTab:    ui.NewSignal(0),
		popPinned: ui.NewSignal(false),
		popPanel:  ui.NewSignal(0),
		toast:     ui.NewSignal(""),
		volume:        ui.NewSignal(0.8),
		mainVisible:   ui.NewSignal(true),
		popVisible:    ui.NewSignal(false),
		listScroll:    ui.NewScrollState(),
		lyricScroll:   ui.NewScrollState(),
		popScroll:     ui.NewScrollState(),
		plDialogOpen:  ui.NewSignal(false),
		plDialogName:  ui.NewSignal(""),
		delDialogOpen: ui.NewSignal(false),
	}
	a.mainScrub.init()
	a.popScrub.init()
	return a
}

func userDataDir(sub string) string {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		dir = filepath.Join(os.TempDir(), "lark-music")
	}
	return filepath.Join(dir, sub)
}

func (a *app) post(fn func()) {
	mygo.RunOnMain(fn)
}

func (a *app) showMain() {
	if a.win == nil {
		return
	}
	if !a.popPinned.Peek() {
		a.hidePopover()
	}
	if a.win.IsMinimized() {
		a.win.Restore()
	}
	a.win.Show()
	a.win.Focus()
	a.mainVisible.Set(true)
	a.syncDock()
	mygo.App.Focus()
}

// switchToMini hides the full window and opens the compact mini window
// pinned on the current display so the user can move or keep it around.
func (a *app) switchToMini() {
	if a.win != nil && a.win.IsVisible() {
		a.win.Hide()
		a.mainVisible.Set(false)
	}
	a.popPinned.Set(true)
	a.showPopover(true)
}

func (a *app) stepVolume(delta float64) {
	v := min(1.0, max(0.0, a.volume.Peek()+delta))
	a.volume.Set(v)
	a.pl.SetVolume(v)
}

func (a *app) syncDock() {
	if runtime.GOOS != "darwin" {
		return
	}
	winOpen := a.win != nil && (a.win.IsVisible() || a.win.IsMinimized())
	if a.settings.AppIcon == "menubar" && !winOpen {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	} else {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyRegular)
	}
}

func (a *app) addMusicFolders() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       "添加音乐文件夹",
			ButtonLabel: "添加",
			Directory:   true,
			Multiple:    true,
		})
		if err == nil && len(paths) > 0 {
			a.post(func() {
				a.local.AddFolders(paths...)
				bump(a.libRev)
			})
		}
	}()
}

// watchPlaybackClock ticks at whole-second boundaries (plus exact next lyric
// line boundaries when lyrics exist), and stops completely whenever the window
// is hidden or paused — keeping idle & playback CPU usage minimal.
func (a *app) watchPlaybackClock(visible *ui.Signal[bool]) {
	c := ui.Current()
	ui.Watch(func() bool {
		return a.ps.playing.Get() && a.ps.ready.Get() && visible.Get()
	}, func(live, _ bool) {
		if !live {
			return
		}
		var cancel func()
		var schedule func()
		nextDelay := func(pos time.Duration) time.Duration {
			d := time.Second - pos%time.Second + 15*time.Millisecond
			lines, _ := a.pl.Lyrics()
			if len(lines) > 0 {
				idx := lyrics.Index(lines, pos)
				if next := idx + 1; next >= 0 && next < len(lines) {
					if until := lines[next].At - pos + 15*time.Millisecond; until > 0 && until < d {
						d = until
					}
				}
			}
			return max(80*time.Millisecond, d)
		}
		schedule = func() {
			pos := a.pl.Position()
			a.ps.pos.Set(pos)
			a.syncLyricIndex(pos)
			if !a.pl.Playing() || !a.pl.Ready() || !visible.Peek() {
				return
			}
			cancel = c.After(nextDelay(pos), schedule)
		}
		pos := a.pl.Position()
		a.ps.pos.Set(pos)
		a.syncLyricIndex(pos)
		cancel = c.After(nextDelay(pos), schedule)
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
}

func Run() error {
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(96 << 20)
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}

	a := newApp()
	mygo.App.WhenReady(func() {
		a.settings = loadSettings()
		a.settings.applyAppearance()
		a.local = local.New(userDataDir("library"))
		a.art = newArtCache(a.post)
		a.pl = player.New(func(fn func()) {
			a.post(func() {
				fn()
				a.syncPlayer()
			})
		}, a.local)
		a.pl.OnState = a.syncPlayer
		a.pl.Normalize = func() bool { return a.settings.Normalize }
		a.pl.Changed = func() { a.saveSession() }

		a.volume.Set(a.settings.Volume)
		a.pl.SetVolume(a.settings.Volume)

		a.local.OnChange(func() {
			a.post(func() { bump(a.libRev) })
		})

		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:                "Lark",
			Width:                780,
			Height:               520,
			MinWidth:             640,
			MinHeight:            440,
			StateKey:             "lark-main",
			TitleBarStyle:        mygo.TitleBarHidden,
			TitleBarHeight:       40,
			TrafficLightPosition: &mygo.Point{X: 16, Y: 16},
			Vibrancy:             mygo.VibrancySidebar,
			BackgroundColor:      "light-dark(#ffffff, #141517)",
			Content:              ui.View(a.mainView),
		})
		a.win.OnShow(func() {
			a.mainVisible.Set(true)
			a.syncDock()
		})
		a.win.OnHide(func() {
			a.mainVisible.Set(false)
			a.syncDock()
			go debug.FreeOSMemory()
		})
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if a.quitting {
				return
			}
			e.PreventDefault()
			a.win.Hide()
		})

		a.initPopover()
		a.initTray()
		a.syncDock()
		a.restoreSession()
		if len(a.local.Folders()) > 0 {
			a.local.Rescan()
		}
	})

	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.quitting = true
		a.settings.Volume = a.volume.Peek()
		a.settings.save()
		a.saveSession()
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(bool) { a.showMain() })
	mygo.App.OnSecondInstance(func([]string, string) { a.showMain() })

	return mygo.App.Run()
}
