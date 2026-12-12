//go:build !darwin && !windows

package screenoff

import "errors"

func readAudio() (AudioState, error) { return AudioState{}, errors.New("unsupported") }
func setAudioVolume(int) error       { return errors.New("unsupported") }
func setAudioMute(bool) error        { return errors.New("unsupported") }
func readBrightness() (int, error)   { return 0, errors.New("unsupported") }
func setBrightness(int) error        { return errors.New("unsupported") }
func mediaAvailable() bool           { return false }
func mediaAction(string) error       { return errors.New("unsupported") }

func volumeWritable() bool         { return false }
func explicitPauseAvailable() bool { return false }
