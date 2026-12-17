// Package local manages Lark's multi-folder local music library, favorites,
// cross-folder playlists, covers, and timed lyrics.
package local

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"lark/internal/music"
)

const keepRecent = 100

// Source holds the scanned local audio library and persists folders, likes,
// and custom playlists to library.json.
type Source struct {
	dir string
	cat atomic.Pointer[catalog]

	mu         sync.RWMutex
	lib        library
	external   map[string]*item
	onChange   func()
	scanning   bool
	scanGen    int64
	cancelScan func()
	scanDone   chan struct{}
	saves      int64

	saveMu sync.Mutex
	saved  int64
}

func New(dataDir string) *Source {
	s := &Source{dir: dataDir, external: map[string]*item{}}
	if b, err := os.ReadFile(s.libraryPath()); err == nil {
		if err := json.Unmarshal(b, &s.lib); err != nil {
			log.Printf("local: reading library: %v", err)
		}
	}
	s.cat.Store(buildCatalog(s.loadIndex(s.lib.Folders), s.lib.Overrides))
	return s
}

func (s *Source) OnChange(fn func()) {
	s.mu.Lock()
	s.onChange = fn
	s.mu.Unlock()
}

func (s *Source) notify() {
	s.mu.RLock()
	fn := s.onChange
	s.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

func (s *Source) Folders() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.lib.Folders)
}

func (s *Source) AddFolders(paths ...string) {
	s.changeFolders(func(folders []string) []string {
		for _, p := range paths {
			if p == "" {
				continue
			}
			if abs := cleanPath(p); !slices.Contains(folders, abs) {
				folders = append(folders, abs)
			}
		}
		return folders
	})
}

func (s *Source) RemoveFolder(path string) {
	abs := cleanPath(path)
	s.changeFolders(func(folders []string) []string {
		return slices.DeleteFunc(folders, func(f string) bool { return f == abs })
	})
}

func (s *Source) changeFolders(fn func([]string) []string) {
	err := s.change(func() error {
		s.lib.Folders = fn(s.lib.Folders)
		return nil
	}, false)
	if err != nil {
		log.Printf("local: saving library: %v", err)
	}
	s.Rescan()
	s.notify()
}

func cleanPath(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return filepath.Clean(path)
}

func (s *Source) Scanning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.scanning
}

func (s *Source) TrackCount() int { return len(s.cat.Load().items) }

func (s *Source) AllTracks() []music.Track {
	return publicTracks(s.cat.Load().items)
}

// TracksInFolder returns tracks residing inside folder.
func (s *Source) TracksInFolder(folder string) []music.Track {
	cat := s.cat.Load()
	var found []*item
	for _, it := range cat.items {
		if within(it.Path, folder) {
			found = append(found, it)
		}
	}
	return publicTracks(found)
}

func (s *Source) SearchTracks(query string) []music.Track {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return s.AllTracks()
	}
	cat := s.cat.Load()
	var found []*item
	for _, it := range cat.items {
		ok := true
		for _, w := range words {
			if !strings.Contains(it.search, w) {
				ok = false
				break
			}
		}
		if ok {
			found = append(found, it)
		}
	}
	return publicTracks(found)
}

func (s *Source) LikedTracks() []music.Track {
	s.mu.RLock()
	likes := slices.Clone(s.lib.Likes)
	s.mu.RUnlock()
	return s.cat.Load().resolve(likes)
}

func (s *Source) IsLiked(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Contains(s.lib.Likes, id)
}

func (s *Source) Like(id string, on bool) error {
	return s.change(func() error {
		at := slices.Index(s.lib.Likes, id)
		switch {
		case on && at < 0:
			s.lib.Likes = slices.Insert(s.lib.Likes, 0, id)
		case !on && at >= 0:
			s.lib.Likes = slices.Delete(s.lib.Likes, at, at+1)
		}
		return nil
	}, true)
}

func (s *Source) ToggleLike(id string) bool {
	next := !s.IsLiked(id)
	_ = s.Like(id, next)
	return next
}

func (s *Source) Played(track music.Track) {
	if track.ID == "" {
		return
	}
	_ = s.change(func() error {
		recent := slices.DeleteFunc(s.lib.Recent, func(id string) bool { return id == track.ID })
		recent = slices.Insert(recent, 0, track.ID)
		s.lib.Recent = recent[:min(len(recent), keepRecent)]
		return nil
	}, false)
}

func (s *Source) RecentTracks() []music.Track {
	s.mu.RLock()
	recent := slices.Clone(s.lib.Recent)
	s.mu.RUnlock()
	return s.cat.Load().resolve(recent)
}

func publicPlaylist(p *playlist, cat *catalog) music.Playlist {
	out := music.Playlist{ID: p.ID, Name: p.Name}
	for _, id := range p.Tracks {
		it, ok := cat.byID[id]
		if !ok {
			continue
		}
		out.TrackCount++
		if out.ImageURL == "" {
			out.ImageURL = it.imageURL
		}
	}
	return out
}

func (s *Source) Playlists() []music.Playlist {
	cat := s.cat.Load()
	s.mu.RLock()
	defer s.mu.RUnlock()
	lists := make([]music.Playlist, len(s.lib.Playlists))
	for i := range s.lib.Playlists {
		lists[i] = publicPlaylist(&s.lib.Playlists[i], cat)
	}
	return lists
}

func (s *Source) Playlist(id string) (*music.Playlist, error) {
	cat := s.cat.Load()
	s.mu.RLock()
	defer s.mu.RUnlock()
	p := s.lib.playlist(id)
	if p == nil {
		return nil, noPlaylist(id)
	}
	out := publicPlaylist(p, cat)
	out.Tracks = cat.resolve(p.Tracks)
	return &out, nil
}

func (s *Source) CreatePlaylist(name string) (*music.Playlist, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("playlist name is empty")
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return nil, err
	}
	id := hex.EncodeToString(b[:])
	err := s.change(func() error {
		s.lib.Playlists = append(s.lib.Playlists, playlist{ID: id, Name: name})
		return nil
	}, true)
	if err != nil {
		return nil, err
	}
	return &music.Playlist{ID: id, Name: name}, nil
}

func (s *Source) RenamePlaylist(id, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("playlist name is empty")
	}
	return s.changePlaylist(id, func(p *playlist) error {
		p.Name = name
		return nil
	})
}

func (s *Source) DeletePlaylist(id string) error {
	return s.change(func() error {
		at := slices.IndexFunc(s.lib.Playlists, func(p playlist) bool { return p.ID == id })
		if at < 0 {
			return noPlaylist(id)
		}
		s.lib.Playlists = slices.Delete(s.lib.Playlists, at, at+1)
		return nil
	}, true)
}

func (s *Source) AddToPlaylist(id string, trackIDs ...string) error {
	return s.changePlaylist(id, func(p *playlist) error {
		for _, t := range trackIDs {
			if !slices.Contains(p.Tracks, t) {
				p.Tracks = append(p.Tracks, t)
			}
		}
		return nil
	})
}

func (s *Source) RemoveFromPlaylist(id string, trackIDs ...string) error {
	return s.changePlaylist(id, func(p *playlist) error {
		p.Tracks = slices.DeleteFunc(p.Tracks, func(t string) bool { return slices.Contains(trackIDs, t) })
		return nil
	})
}

var lrcTime = regexp.MustCompile(`\[\d+:\d{2}`)

func (s *Source) lookup(id string) (*item, bool) {
	if it, ok := s.cat.Load().byID[id]; ok {
		return it, true
	}
	s.mu.RLock()
	it, ok := s.external[id]
	s.mu.RUnlock()
	return it, ok
}

// LoadExternalFile resolves an audio file opened from Finder/OS into a playable
// track, reusing the library entry when present or registering an ad-hoc entry.
func (s *Source) LoadExternalFile(path string) (music.Track, error) {
	abs := cleanPath(path)
	if it, ok := s.cat.Load().byPath[abs]; ok {
		return it.public(), nil
	}
	info, err := os.Stat(abs)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return music.Track{}, music.ErrUnavailable
	}
	switch strings.ToLower(filepath.Ext(abs)) {
	case ".mp3", ".flac", ".ogg", ".wav", ".m4a", ".aac":
	default:
		return music.Track{}, music.ErrUnavailable
	}
	e, ok := s.readFile(found{path: abs, size: info.Size(), mod: info.ModTime().UnixNano()})
	if !ok {
		return music.Track{}, music.ErrUnavailable
	}
	s.mu.RLock()
	overrides := maps.Clone(s.lib.Overrides)
	s.mu.RUnlock()
	cat := buildCatalog([]entry{e}, overrides)
	if len(cat.items) == 0 {
		return music.Track{}, music.ErrUnavailable
	}
	it := cat.items[0]
	s.mu.Lock()
	if s.external == nil {
		s.external = map[string]*item{}
	}
	s.external[it.id] = it
	s.mu.Unlock()
	return it.public(), nil
}

// Lyrics reads a sidecar .lrc beside the audio file, or timed lyrics in its tags.
func (s *Source) Lyrics(id string) (*music.Lyrics, error) {
	it, ok := s.lookup(id)
	if !ok {
		return nil, music.ErrUnavailable
	}
	base := strings.TrimSuffix(it.Path, filepath.Ext(it.Path))
	for _, ext := range []string{".lrc", ".LRC"} {
		if b, err := os.ReadFile(base + ext); err == nil {
			return &music.Lyrics{LRC: strings.TrimPrefix(string(b), "\xef\xbb\xbf")}, nil
		}
	}
	f, err := os.Open(it.Path)
	if err != nil {
		return &music.Lyrics{}, nil
	}
	defer f.Close()
	var size int64
	if info, err := f.Stat(); err == nil {
		size = info.Size()
	}
	if t := readTags(f, fileType(f, it.Path), size); lrcTime.MatchString(t.lyrics) {
		return &music.Lyrics{LRC: t.lyrics}, nil
	}
	return &music.Lyrics{}, nil
}

// Stream opens metadata for playing a local track from disk.
func (s *Source) Stream(id string) (*music.Stream, error) {
	it, ok := s.lookup(id)
	if !ok {
		return nil, music.ErrUnavailable
	}
	f, err := os.Open(it.Path)
	if err != nil {
		return nil, music.ErrUnavailable
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, music.ErrUnavailable
	}
	return &music.Stream{
		URL:  music.FileURL(it.Path),
		Type: fileType(f, it.Path),
		Size: info.Size(),
		Gain: it.Gain,
		Peak: it.Peak,
	}, nil
}

// TrackMeta holds user-editable metadata overrides for a track.
type TrackMeta struct {
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Album  string `json:"album"`
}

// ParseFilenameMeta derives a fallback title and artist from a file's name.
func ParseFilenameMeta(path string) TrackMeta {
	title, artist := nameOfFile(path)
	return TrackMeta{Title: title, Artist: artist}
}

func (s *Source) Track(id string) (music.Track, bool) {
	it, ok := s.lookup(id)
	if !ok {
		return music.Track{}, false
	}
	return it.public(), true
}

func (s *Source) HasOverride(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.lib.Overrides[id]
	return ok
}

func (s *Source) rebuildCatalog() {
	prev := s.cat.Load()
	entries := make([]entry, len(prev.items))
	for i, it := range prev.items {
		entries[i] = it.raw
	}
	s.mu.RLock()
	overrides := maps.Clone(s.lib.Overrides)
	s.mu.RUnlock()
	s.cat.Store(buildCatalog(entries, overrides))
}

// UpdateTrackMeta persists custom metadata for a track and refreshes the catalog.
func (s *Source) UpdateTrackMeta(id string, meta TrackMeta) (music.Track, error) {
	meta.Title = strings.TrimSpace(meta.Title)
	meta.Artist = strings.TrimSpace(meta.Artist)
	meta.Album = strings.TrimSpace(meta.Album)
	if meta.Title == "" {
		return music.Track{}, errors.New("track title is empty")
	}
	if _, ok := s.cat.Load().byID[id]; !ok {
		return music.Track{}, music.ErrUnavailable
	}
	err := s.change(func() error {
		if s.lib.Overrides == nil {
			s.lib.Overrides = map[string]TrackMeta{}
		}
		s.lib.Overrides[id] = meta
		return nil
	}, false)
	if err != nil {
		return music.Track{}, err
	}
	s.rebuildCatalog()
	s.notify()
	tr, _ := s.Track(id)
	return tr, nil
}

// ResetTrackMeta removes any custom metadata override and restores the file's scanned tags.
func (s *Source) ResetTrackMeta(id string) (music.Track, error) {
	if _, ok := s.cat.Load().byID[id]; !ok {
		return music.Track{}, music.ErrUnavailable
	}
	err := s.change(func() error {
		delete(s.lib.Overrides, id)
		return nil
	}, false)
	if err != nil {
		return music.Track{}, err
	}
	s.rebuildCatalog()
	s.notify()
	tr, _ := s.Track(id)
	return tr, nil
}

type library struct {
	Folders   []string             `json:"folders,omitempty"`
	Likes     []string             `json:"likes,omitempty"`
	Playlists []playlist           `json:"playlists,omitempty"`
	Recent    []string             `json:"recent,omitempty"`
	Overrides map[string]TrackMeta `json:"overrides,omitempty"`
}

type playlist struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Tracks []string `json:"tracks,omitempty"`
}

func (l *library) playlist(id string) *playlist {
	for i := range l.Playlists {
		if l.Playlists[i].ID == id {
			return &l.Playlists[i]
		}
	}
	return nil
}

func noPlaylist(id string) error { return fmt.Errorf("no playlist %q", id) }

func (s *Source) libraryPath() string { return filepath.Join(s.dir, "library.json") }

func (s *Source) changePlaylist(id string, fn func(*playlist) error) error {
	return s.change(func() error {
		p := s.lib.playlist(id)
		if p == nil {
			return noPlaylist(id)
		}
		return fn(p)
	}, true)
}

func (s *Source) change(fn func() error, notify bool) error {
	s.mu.Lock()
	if err := fn(); err != nil {
		s.mu.Unlock()
		return err
	}
	b, err := json.MarshalIndent(&s.lib, "", "  ")
	s.saves++
	seq := s.saves
	s.mu.Unlock()
	if err == nil {
		s.saveMu.Lock()
		if seq > s.saved {
			if err = writeAtomic(s.libraryPath(), b); err == nil {
				s.saved = seq
			}
		}
		s.saveMu.Unlock()
	}
	if notify {
		s.notify()
	}
	return err
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	err = errors.Join(err, f.Close())
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
