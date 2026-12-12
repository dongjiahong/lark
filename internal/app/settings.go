package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"lark/internal/player"
)

type settings struct {
	Appearance      string  `json:"appearance"`      // "system", "light", "dark"
	AppIcon         string  `json:"appIcon"`         // "dock-and-menubar", "menubar"
	Volume          float64 `json:"volume"`
	Normalize       bool    `json:"normalize"`
	MenuBarControls bool    `json:"menuBarControls"` // 状态栏直接显示播放/上下首控制
}

func defaultSettings() settings {
	return settings{
		Appearance:      "dark",
		AppIcon:         "dock-and-menubar",
		Volume:          0.8,
		Normalize:       true,
		MenuBarControls: true,
	}
}

func settingsPath() string { return userDataDir("settings.json") }
func sessionPath() string  { return userDataDir("session.json") }

func loadSettings() settings {
	s := defaultSettings()
	b, err := os.ReadFile(settingsPath())
	if err != nil {
		return s
	}
	_ = json.Unmarshal(b, &s)
	if s.Volume < 0 || s.Volume > 1 {
		s.Volume = 0.8
	}
	if s.Appearance != "light" && s.Appearance != "system" {
		s.Appearance = "dark"
	}
	if s.AppIcon != "menubar" {
		s.AppIcon = "dock-and-menubar"
	}
	return s
}

func (s settings) save() {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(settingsPath()), 0o755)
	_ = os.WriteFile(settingsPath(), b, 0o644)
}

func (s settings) applyAppearance() {
	src := mygo.ThemeSystem
	switch s.Appearance {
	case "light":
		src = mygo.ThemeLight
	case "dark":
		src = mygo.ThemeDark
	}
	if src != mygo.Theme.Source() {
		mygo.Theme.SetSource(src)
	}
}

func (a *app) saveSession() {
	sess, ok := a.pl.Session()
	if !ok {
		return
	}
	b, err := json.Marshal(sess)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(sessionPath()), 0o755)
	_ = os.WriteFile(sessionPath(), b, 0o644)
}

func (a *app) restoreSession() {
	b, err := os.ReadFile(sessionPath())
	if err != nil {
		return
	}
	var sess player.Session
	if err := json.Unmarshal(b, &sess); err != nil {
		return
	}
	a.pl.Restore(sess)
}
