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

func TestExternalGammaIsNextExplicitBaseline(t *testing.T) {
	base := gammaTable{[]float32{0, .23, .91}, []float32{0, .3, .85}, []float32{0, .4, .99}}
	p := filepath.Join(t.TempDir(), "state.json")
	old := scaleGamma(base, 20)
	if e := writeJSON(p, gammaRecord{Identity: "A", Base: base, Applied: old, Percent: 20, PriorPercent: 100}); e != nil {
		t.Fatal(e)
	}
	external := scaleGamma(base, 80)
	if !gammaConflict(p, "A", external) {
		t.Fatal("external change not detected")
	}
	current, prior, owned := gammaBaseline(p, "A", external)
	if owned || prior != 100 || !sameGamma(current, external) {
		t.Fatal("stale target reclaimed")
	}
	if !sameGamma(scaleGamma(current, 50), scaleGamma(base, 40)) {
		t.Fatal("not based on latest external image")
	}
	current, prior, owned = gammaBaseline(p, "A", old)
	if !owned || prior != 20 || !sameGamma(current, base) {
		t.Fatal("owned adjustments compounded")
	}
}

func BenchmarkGammaCompare(b *testing.B) {
	n := 1024
	v := make([]float32, n)
	for i := range v {
		v[i] = float32(i) / float32(n-1)
	}
	base := gammaTable{v, v, v}
	actual := scaleGamma(base, 45)
	b.Run("allocated-reference", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if !sameGamma(actual, scaleGamma(base, 45)) {
				b.Fatal("mismatch")
			}
		}
	})
	b.Run("in-place", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if !sameScaledGamma(actual, base, 45) {
				b.Fatal("mismatch")
			}
		}
	})
}
