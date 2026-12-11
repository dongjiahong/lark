// Package music defines the minimal domain types for Lark's local music library and player.
package music

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Album struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	ImageURL string   `json:"imageUrl,omitempty"`
	Artists  []Artist `json:"artists,omitempty"`
	Released string   `json:"released,omitempty"`
}

type Track struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Artists  []Artist `json:"artists,omitempty"`
	Album    Album    `json:"album"`
	Duration int64    `json:"duration"` // milliseconds
	Path     string   `json:"path,omitempty"`
}

func (t *Track) ArtistNames() string {
	names := make([]string, len(t.Artists))
	for i, a := range t.Artists {
		names[i] = a.Name
	}
	return strings.Join(names, ", ")
}

func (t *Track) Length() time.Duration { return time.Duration(t.Duration) * time.Millisecond }

type Playlist struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	ImageURL   string  `json:"imageUrl,omitempty"`
	TrackCount int     `json:"trackCount,omitempty"`
	Tracks     []Track `json:"tracks,omitempty"`
}

type Stream struct {
	URL  string  `json:"url"`
	Type string  `json:"type"` // mp3, flac, ogg, wav, m4a or aac
	Size int64   `json:"size,omitempty"`
	Peak float64 `json:"peak,omitempty"`
	Gain float64 `json:"gain,omitempty"`
}

type Lyrics struct {
	LRC         string      `json:"lrc,omitempty"`
	Translation string      `json:"translation,omitempty"`
	Lines       []LyricLine `json:"lines,omitempty"`
}

type LyricLine struct {
	Start       int64       `json:"start"`
	End         int64       `json:"end,omitempty"`
	Text        string      `json:"text,omitempty"`
	Translation string      `json:"translation,omitempty"`
	Words       []LyricWord `json:"words,omitempty"`
}

type LyricWord struct {
	Start int64  `json:"start"`
	End   int64  `json:"end"`
	Text  string `json:"text"`
}

var ErrUnavailable = errors.New("not available")

// ReadLocal reads a file:// URL from disk.
func ReadLocal(u string) ([]byte, error) {
	path, ok := PathOf(u)
	if !ok {
		return nil, ErrUnavailable
	}
	return os.ReadFile(path)
}

// FileURL returns the file:// URL of a local filesystem path.
func FileURL(path string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

// PathOf returns the filesystem path named by a file:// URL.
func PathOf(u string) (string, bool) {
	if !strings.HasPrefix(u, "file:") {
		return "", false
	}
	parsed, err := url.Parse(u)
	if err != nil || parsed.Path == "" {
		return "", false
	}
	path := parsed.Path
	if runtime.GOOS == "windows" {
		path = strings.TrimPrefix(path, "/")
	}
	return filepath.FromSlash(path), true
}
