package dozedesk

func (o *remoteOps) getBrightness() (int, string, error) {
	if o.brightnessInfo != nil {
		return o.brightnessInfo()
	}
	v, e := o.brightness()
	return v, "hardware", e
}

// Viewing scenes never call sleep, mute/unmute, or media commands.
// Report individual outcomes; no hidden increase in volume.
func (a *agent) viewingScene(ops *remoteOps, action string, prefs remotePreferences, expectedMethod string) M {
	preset := prefs.preset(action)
	brightness := "unavailable"
	if v, kind := ops.capabilities().selectMethod(prefs.BrightnessMethod); v != nil {
		if expectedMethod != "" && expectedMethod != kind {
			return M{"ok": false, "action": action, "brightness": "method changed", "audio": "unchanged"}
		}
		if ops.applyBrightness(kind, preset.Brightness) == nil {
			brightness = "applied"
		} else {
			brightness = "failed"
		}
	}
	audio := "unchanged"
	if preset.VolumeMode != "keep" && brightness == "applied" {
		if s, e := ops.audio(); e != nil {
			audio = "unavailable"
		} else if s.Volume != preset.Volume && (preset.VolumeMode == "set" || s.Volume > preset.Volume) {
			if ops.canSetVolume != nil && !ops.canSetVolume() {
				audio = "unavailable"
			} else if ops.volume(preset.Volume) == nil {
				if preset.VolumeMode == "cap" {
					audio = "limited"
				} else {
					audio = "set"
				}
			} else {
				audio = "failed"
			}
		}
	}
	return M{"ok": brightness == "applied" && (audio == "unchanged" || audio == "limited" || audio == "set"), "action": action, "brightness": brightness, "brightness_target": preset.Brightness, "audio": audio}
}
