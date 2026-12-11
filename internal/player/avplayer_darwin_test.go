//go:build darwin

package player

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenNativePlayerWAV(t *testing.T) {
	// Generate a tiny 0.2s silent 16-bit PCM WAV file in t.TempDir().
	const (
		sampleRate = 44100
		channels   = 2
		samples    = sampleRate / 5 // 0.2s
		dataBytes  = samples * channels * 2
	)
	buf := make([]byte, 44+dataBytes)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataBytes))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(buf[22:24], channels)
	binary.LittleEndian.PutUint32(buf[24:28], sampleRate)
	binary.LittleEndian.PutUint32(buf[28:32], sampleRate*channels*2)
	binary.LittleEndian.PutUint16(buf[32:34], channels*2)
	binary.LittleEndian.PutUint16(buf[34:36], 16)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataBytes))

	wavPath := filepath.Join(t.TempDir(), "silent.wav")
	if err := os.WriteFile(wavPath, buf, 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := openNativePlayer(wavPath)
	if err != nil {
		t.Fatalf("openNativePlayer failed: %v", err)
	}
	defer out.Close()

	if dur := out.Duration(); dur < 150*time.Millisecond || dur > 250*time.Millisecond {
		t.Fatalf("unexpected duration: %v", dur)
	}
	out.SetVolume(0.0)
	out.Seek(50 * time.Millisecond)
	if pos := out.Position(); pos < 30*time.Millisecond || pos > 90*time.Millisecond {
		t.Fatalf("unexpected seek position: %v", pos)
	}
}
