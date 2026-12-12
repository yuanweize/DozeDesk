package dozedesk

import (
	"errors"
	"os"
	"path/filepath"
)

type scenePreset struct {
	Brightness int    `json:"brightness"`
	VolumeMode string `json:"volume_mode"`
	Volume     int    `json:"volume"`
}
type remotePreferences struct {
	BrightnessMethod string      `json:"brightness_method"`
	Normal           scenePreset `json:"normal"`
	Movie            scenePreset `json:"movie"`
	NightMovie       scenePreset `json:"nightmovie"`
}

func defaultPreferences() remotePreferences {
	return remotePreferences{"auto", scenePreset{100, "keep", 100}, scenePreset{45, "keep", 50}, scenePreset{20, "cap", 25}}
}
func (p remotePreferences) validate() error {
	switch p.BrightnessMethod {
	case "auto", "hardware", "software":
	default:
		return errors.New("Invalid brightness method")
	}
	for _, s := range []scenePreset{p.Normal, p.Movie, p.NightMovie} {
		if s.Brightness < 15 || s.Brightness > 100 || s.Volume < 0 || s.Volume > 100 {
			return errors.New("Scene brightness must be 15–100; volume 0–100")
		}
		switch s.VolumeMode {
		case "keep", "cap", "set":
		default:
			return errors.New("Invalid scene volume mode")
		}
	}
	return nil
}
func preferencesPath(dir, id string) string {
	return filepath.Join(dir, "remote-devices", id+".prefs.json")
}
func loadPreferences(dir, id string) remotePreferences {
	p := defaultPreferences()
	var saved remotePreferences
	path := preferencesPath(dir, id)
	if s, e := os.Stat(path); e == nil && s.Size() <= 4096 && readJSON(path, &saved) == nil && saved.validate() == nil {
		return saved
	}
	return p
}
func (p remotePreferences) preset(action string) scenePreset {
	switch action {
	case "scene.normal":
		return p.Normal
	case "scene.movie":
		return p.Movie
	default:
		return p.NightMovie
	}
}

type brightnessCapabilities struct {
	Hardware        *int `json:"hardware"`
	Software        *int `json:"software"`
	SoftwareActive  bool `json:"software_active"`
	Conflict        bool `json:"conflict"`
	MonitorControl  bool `json:"monitor_control"`
	SoftwareSession bool `json:"software_session"`
}

func intPtr(n int) *int { return &n }
func (c brightnessCapabilities) selectMethod(preference string) (*int, string) {
	// Explicit choices never silently write via another backend.
	switch preference {
	case "hardware":
		if c.Hardware != nil {
			return c.Hardware, "hardware"
		}
	case "software":
		if c.Software != nil {
			return c.Software, "software"
		}
	default:
		// Auto always prefers hardware. Any existing software dim is independent.
		if c.Hardware != nil {
			return c.Hardware, "hardware"
		}
		if c.Software != nil {
			return c.Software, "software"
		}
	}
	return nil, ""
}
func (o *remoteOps) capabilities() brightnessCapabilities {
	if o.brightnessCaps != nil {
		return o.brightnessCaps()
	}
	v, k, e := o.getBrightness()
	if e != nil {
		return brightnessCapabilities{}
	}
	if k == "software" {
		return brightnessCapabilities{Software: intPtr(v)}
	}
	return brightnessCapabilities{Hardware: intPtr(v)}
}
func (o *remoteOps) applyBrightness(kind string, v int) error {
	if o.setBrightnessMethod != nil {
		return o.setBrightnessMethod(kind, v)
	}
	return o.setBrightness(v)
}
