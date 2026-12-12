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
func (a *agent) viewingScene(ops *remoteOps, action string) M {
	target := map[string]int{"scene.normal": 100, "scene.movie": 45, "scene.nightmovie": 20}[action]
	brightness := "unavailable"
	if _, _, e := ops.getBrightness(); e == nil {
		if ops.setBrightness(target) == nil {
			brightness = "applied"
		} else {
			brightness = "failed"
		}
	}
	audio := "unchanged"
	if action == "scene.nightmovie" && brightness == "applied" {
		if s, e := ops.audio(); e != nil {
			audio = "unavailable"
		} else if s.Volume > 25 {
			if ops.canSetVolume != nil && !ops.canSetVolume() {
				audio = "unavailable"
			} else if ops.volume(25) == nil {
				audio = "limited"
			} else {
				audio = "failed"
			}
		}
	}
	return M{"ok": brightness == "applied" && (audio == "unchanged" || audio == "limited"), "action": action, "brightness": brightness, "brightness_target": target, "audio": audio}
}
