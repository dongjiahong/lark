//go:build !darwin

package player

import "errors"

func openNativePlayer(string) (audioOut, error) {
	return nil, errors.New("native AVAudioPlayer is darwin-only")
}
