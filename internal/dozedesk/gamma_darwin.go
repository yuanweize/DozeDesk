package dozedesk

// CoreGraphics is the public macOS software-dimming fallback. Preserve the
// existing per-channel color table rather than replacing it with a linear ramp.
// On macOS 27 the table reverts when its owning process exits. Retain the
// existing worker only while an explicitly requested software dim is active.
import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
)

type gammaTable struct{ R, G, B []float32 }
type gammaRecord struct {
	Identity     string
	Base         gammaTable
	Applied      gammaTable
	Percent      int
	PriorPercent int
}
type gammaAPI struct {
	main                               func() uint32
	active, asleep, mirrored, capacity func(uint32) uint32
	vendor, model, serial, unit        func(uint32) uint32
	get                                func(uint32, uint32, *float32, *float32, *float32, *uint32) int32
	set                                func(uint32, uint32, *float32, *float32, *float32) int32
}

var gammaOnce sync.Once
var gamma gammaAPI
var gammaErr error
var softwareLease atomic.Bool
var leaseChecked time.Time // guarded by the agent action mutex

func loadGamma() error {
	gammaOnce.Do(func() {
		cg, e := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if e != nil {
			gammaErr = e
			return
		}

		for _, s := range []struct {
			lib  uintptr
			name string
			fn   any
		}{
			{cg, "CGMainDisplayID", &gamma.main}, {cg, "CGDisplayIsActive", &gamma.active}, {cg, "CGDisplayIsAsleep", &gamma.asleep}, {cg, "CGDisplayIsInMirrorSet", &gamma.mirrored}, {cg, "CGDisplayGammaTableCapacity", &gamma.capacity}, {cg, "CGDisplayVendorNumber", &gamma.vendor}, {cg, "CGDisplayModelNumber", &gamma.model}, {cg, "CGDisplaySerialNumber", &gamma.serial}, {cg, "CGDisplayUnitNumber", &gamma.unit}, {cg, "CGGetDisplayTransferByTable", &gamma.get}, {cg, "CGSetDisplayTransferByTable", &gamma.set},
		} {
			p, e := purego.Dlsym(s.lib, s.name)
			if e != nil {
				gammaErr = e
				return
			}
			purego.RegisterFunc(s.fn, p)
		}
	})
	return gammaErr
}
func gammaIdentity(id uint32) (string, error) {
	v, m, s, u := gamma.vendor(id), gamma.model(id), gamma.serial(id), gamma.unit(id)
	if v == 0 || m == 0 {
		return "", errors.New("display identity unavailable")
	}
	// Include the unit and current display ID to avoid reusing calibration
	// across a changed connection. Matching the entire applied table is also
	// mandatory before any restoration.
	return fmt.Sprintf("%08x:%08x:%08x:%08x:%08x", v, m, s, u, id), nil
}
func validGamma(t gammaTable) bool {
	n := len(t.R)
	if n < 2 || n > 4096 || len(t.G) != n || len(t.B) != n {
		return false
	}
	for _, ch := range [][]float32{t.R, t.G, t.B} {
		for _, v := range ch {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 || v > 1.01 {
				return false
			}
		}
		if ch[n-1] < .04 {
			return false
		}
	}
	return true
}
func sameGamma(a, b gammaTable) bool {
	if !validGamma(a) || !validGamma(b) || len(a.R) != len(b.R) {
		return false
	}
	for i, ac := range [][]float32{a.R, a.G, a.B} {
		bc := [][]float32{b.R, b.G, b.B}[i]
		for j, v := range ac {
			if math.Abs(float64(v-bc[j])) > .0025 {
				return false
			}
		}
	}
	return true
}
func scaleGamma(t gammaTable, p int) gammaTable {
	f := float32(p) / 100
	scale := func(in []float32) []float32 {
		out := make([]float32, len(in))
		for i, v := range in {
			out[i] = v * f
		}
		return out
	}
	return gammaTable{scale(t.R), scale(t.G), scale(t.B)}
}
func readGamma(id uint32) (gammaTable, error) {
	n := gamma.capacity(id)
	if n < 2 || n > 4096 {
		return gammaTable{}, errors.New("unsupported gamma table capacity")
	}
	t := gammaTable{make([]float32, n), make([]float32, n), make([]float32, n)}
	var k uint32
	if rc := gamma.get(id, n, &t.R[0], &t.G[0], &t.B[0], &k); rc != 0 || k < 2 || k > n {
		return gammaTable{}, fmt.Errorf("gamma read failed: %d", rc)
	}
	t.R = t.R[:k]
	t.G = t.G[:k]
	t.B = t.B[:k]
	if !validGamma(t) {
		return gammaTable{}, errors.New("unsafe gamma table")
	}
	return t, nil
}
func mainGamma() (uint32, string, gammaTable, error) {
	if e := loadGamma(); e != nil {
		return 0, "", gammaTable{}, e
	}
	id := gamma.main()
	if id == 0 || gamma.active(id) == 0 || gamma.asleep(id) != 0 || gamma.mirrored(id) != 0 {
		return 0, "", gammaTable{}, errors.New("main display inactive, asleep or mirrored")
	}
	key, e := gammaIdentity(id)
	if e != nil {
		return 0, "", gammaTable{}, e
	}
	t, e := readGamma(id)
	return id, key, t, e
}
func gammaFolder() (string, error) {
	dir, e := stateDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(dir, "gamma-state"), nil
}
func gammaFile(key string) (string, error) {
	dir, e := gammaFolder()
	if e != nil {
		return "", e
	}
	return filepath.Join(dir, digest(key)+".json"), nil
}
func canStoreGamma(p string) error {
	if _, e := os.Stat(p); e == nil {
		return nil
	} else if !os.IsNotExist(e) {
		return e
	}
	entries, e := os.ReadDir(filepath.Dir(p))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if len(entries) >= 8 {
		return errors.New("too many saved display calibrations; restore the original displays first")
	}
	return nil
}
func matchingGamma(p, key string, t gammaTable) (gammaRecord, bool) {
	var rec gammaRecord
	if info, e := os.Stat(p); e != nil || info.Size() > 512*1024 {
		return gammaRecord{}, false
	}
	if readJSON(p, &rec) != nil || rec.Identity != key || rec.Percent < 15 || rec.Percent > 100 || !validGamma(rec.Base) || !sameGamma(rec.Applied, scaleGamma(rec.Base, rec.Percent)) {
		return gammaRecord{}, false
	}
	if sameGamma(t, rec.Applied) {
		return rec, rec.Percent < 100
	}
	if rec.PriorPercent >= 15 && rec.PriorPercent < 100 && sameGamma(t, scaleGamma(rec.Base, rec.PriorPercent)) {
		rec.Percent = rec.PriorPercent
		rec.Applied = scaleGamma(rec.Base, rec.Percent)
		return rec, true
	}
	return gammaRecord{}, false
}
func softwareBrightness() (int, bool, error) {
	_, key, t, e := mainGamma()
	if e != nil {
		return 0, false, e
	}
	p, e := gammaFile(key)
	if e != nil {
		return 0, false, e
	}
	if rec, ok := matchingGamma(p, key, t); ok {
		softwareLease.Store(true)
		return rec.Percent, true, nil
	}
	softwareLease.Store(false)
	// Relative to current system calibration; an external change invalidates
	// the old baseline. Never overwrite another app's new color table blindly.
	return 100, false, nil
}
func setSoftwareBrightness(v int) error {
	if v < 15 || v > 100 {
		return errors.New("software dimming range is 15–100")
	}
	id, key, current, e := mainGamma()
	if e != nil {
		return e
	}
	p, e := gammaFile(key)
	if e != nil {
		return e
	}
	base := current
	prior := 100
	if rec, ok := matchingGamma(p, key, current); ok {
		base = rec.Base
		prior = rec.Percent
	} else if v == 100 {
		softwareLease.Store(false)
		if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
			return e
		}
		_ = os.Remove(filepath.Dir(p))
		return nil
	}
	target := scaleGamma(base, v)
	// Refuse to alter already very dark or invalid tables.
	if !validGamma(target) {
		return errors.New("requested gamma table is too dark")
	}
	// Persist the intended baseline/target before applying; only accept this
	// record on subsequent reads if the OS table actually matches the target.
	if e = canStoreGamma(p); e != nil {
		return e
	}
	if e = writeJSON(p, gammaRecord{Identity: key, Base: base, Applied: target, Percent: v, PriorPercent: prior}); e != nil {
		return e
	}

	// Recheck identity and current table immediately before the mutation.
	id2, key2, now, e := mainGamma()
	if e != nil || id2 != id || key2 != key || !sameGamma(current, now) {
		return errors.New("display changed before dimming")
	}
	if rc := gamma.set(id, uint32(len(target.R)), &target.R[0], &target.G[0], &target.B[0]); rc != 0 {
		return fmt.Errorf("gamma write failed: %d", rc)
	}
	actual, e := readGamma(id)
	if e != nil || !sameGamma(actual, target) {
		return errors.New("software dimming readback did not match")
	}
	softwareLease.Store(v < 100)
	leaseChecked = time.Now()
	if v == 100 {
		if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
			return e
		}
		_ = os.Remove(filepath.Dir(p))
	}
	return nil
}

// Called only after the service has stopped; preserve state if the display
// is asleep/unavailable so a later retry can restore the original calibration.
func restoreOwnedBrightness() error {
	folder, e := gammaFolder()
	if e != nil {
		return e
	}
	entries, e := os.ReadDir(folder)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if len(entries) == 0 {
		return nil
	}
	_, key, t, e := mainGamma()
	if e != nil {
		return e
	}
	p, e := gammaFile(key)
	if e != nil {
		return e
	}
	if _, ok := matchingGamma(p, key, t); ok {
		if e = setSoftwareBrightness(100); e != nil {
			return e
		}
	} else if _, e = os.Stat(p); e == nil {
		// Current calibration changed externally; do not overwrite it.
		if e = os.Remove(p); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	entries, e = os.ReadDir(folder)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if len(entries) > 0 {
		return errors.New("saved calibration for another display remains; reconnect it as primary and restore before uninstall")
	}
	return os.Remove(folder)
}

// No permanent helper or power assertion. A dimmed, awake display needs
// this same worker alive. Recheck only when idle, and stop retaining it if
// the OS/display/another app changes the table. On a crash, upgrade or
// screen sleep the OS may restore calibration; never auto-darken on boot.
func (a *agent) displayLeasePending(now time.Time) bool {
	if a.remote != nil || !softwareLease.Load() {
		return false
	}
	if !a.mu.TryLock() {
		return true
	}
	defer a.mu.Unlock()
	if now.Sub(leaseChecked) < 3*time.Second {
		return true
	}
	leaseChecked = now
	_, key, t, e := mainGamma()
	if e != nil {
		softwareLease.Store(false)
		return false
	}
	p, e := gammaFile(key)
	if e != nil {
		softwareLease.Store(false)
		return false
	}
	if _, ok := matchingGamma(p, key, t); ok {
		return true
	}
	softwareLease.Store(false)
	return false
}
