package dozedesk

import (
	"math"
	"path/filepath"
	"testing"
)

func TestGammaCalibrationJournal(t *testing.T) {
	base := gammaTable{[]float32{0, .23, .91}, []float32{0, .3, .85}, []float32{0, .4, .99}}
	p := filepath.Join(t.TempDir(), "state.json")
	target := scaleGamma(base, 45)
	if sameGamma(base, target) {
		t.Fatal("dimming has no effect")
	}
	rec := gammaRecord{Identity: "display-A", Base: base, Applied: target, Percent: 45, PriorPercent: 85}
	if e := writeJSON(p, rec); e != nil {
		t.Fatal(e)
	}
	for _, v := range []int{45, 85} {
		r, ok := matchingGamma(p, "display-A", scaleGamma(base, v))
		if !ok || r.Percent != v || !sameGamma(r.Base, base) {
			t.Fatal("recovery", v)
		}
	}
	if _, ok := matchingGamma(p, "display-B", target); ok {
		t.Fatal("cross-display calibration")
	}
	if _, ok := matchingGamma(p, "display-A", scaleGamma(base, 70)); ok {
		t.Fatal("external calibration incorrectly owned")
	}
	rec.Percent = 100
	rec.Applied = base
	rec.PriorPercent = 45
	if e := writeJSON(p, rec); e != nil {
		t.Fatal(e)
	}
	if r, ok := matchingGamma(p, "display-A", target); !ok || r.Percent != 45 {
		t.Fatal("interrupted restore lost prior state")
	}
	if _, ok := matchingGamma(p, "display-A", base); ok {
		t.Fatal("restored table still treated as dimmed")
	}
	bad := gammaTable{[]float32{0, float32(math.NaN())}, []float32{0, 1}, []float32{0, 1}}
	if validGamma(bad) {
		t.Fatal("accepted invalid color data")
	}
}
