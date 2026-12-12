package dozedesk

// CoreGraphics is the public macOS software-dimming fallback. Preserve the
// existing per-channel color table rather than replacing it with a linear ramp.
// On macOS 27 even a newer external gamma table can revert when a previous
// writer exits. After the first native gamma write, retain this same worker
// for the login/service session, without replay or reconciliation writes.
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

// These keys identify writes by this worker, not a stale disk journal from
// another process. Access to the map is serialized by the agent action mutex.
var gammaSessionLease atomic.Bool
var gammaSessionKeys = make(map[string]bool)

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
	values := make([]float32, 3*n)
	t := gammaTable{values[:n:n], values[n : 2*n : 2*n], values[2*n:]}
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

// Compare a scaled calibration in place, avoiding three temporary slices on
// every status query. Native reads still observe the actual live table.
func sameScaledGamma(actual, base gammaTable, p int) bool {
	if !validGamma(actual) || !validGamma(base) || len(actual.R) != len(base.R) {
		return false
	}
	f := float32(p) / 100
	for i, ch := range [][]float32{actual.R, actual.G, actual.B} {
		bc := [][]float32{base.R, base.G, base.B}[i]
		for j, v := range ch {
			if math.Abs(float64(v-bc[j]*f)) > .0025 {
				return false
			}
		}
	}
	return true
}
func readGammaRecord(p, key string) (gammaRecord, bool, bool) {
	var rec gammaRecord
	info, e := os.Stat(p)
	if os.IsNotExist(e) {
		return rec, false, false
	}
	if e != nil || info.Size() > 512*1024 || readJSON(p, &rec) != nil || rec.Identity != key || !validGamma(rec.Base) {
		return gammaRecord{}, false, true
	}
	return rec, true, true
}
func matchGammaRecord(rec gammaRecord, t gammaTable) (gammaRecord, bool) {
	if rec.Percent < 15 || rec.Percent > 100 || !sameScaledGamma(rec.Applied, rec.Base, rec.Percent) {
		return gammaRecord{}, false
	}
	if sameGamma(t, rec.Applied) {
		return rec, rec.Percent < 100
	}
	if rec.PriorPercent >= 15 && rec.PriorPercent < 100 && sameScaledGamma(t, rec.Base, rec.PriorPercent) {
		rec.Percent = rec.PriorPercent
		rec.Applied = scaleGamma(rec.Base, rec.Percent)
		return rec, true
	}
	return gammaRecord{}, false
}
func matchingGamma(p, key string, t gammaTable) (gammaRecord, bool) {
	rec, valid, _ := readGammaRecord(p, key)
	if !valid {
		return gammaRecord{}, false
	}
	return matchGammaRecord(rec, t)
}
func gammaConflict(p, key string, t gammaTable) bool {
	rec, valid, exists := readGammaRecord(p, key)
	if !valid {
		return exists
	}
	if sameGamma(t, rec.Base) {
		return false
	}
	_, ok := matchGammaRecord(rec, t)
	return !ok
}
func inspectSoftwareBrightness() (int, bool, bool, error) {
	_, key, t, e := mainGamma()
	if e != nil {
		return 0, false, false, e
	}
	p, e := gammaFile(key)
	if e != nil {
		return 0, false, false, e
	}
	rec, valid, exists := readGammaRecord(p, key)
	if !valid {
		delete(gammaSessionKeys, key)
		return 100, false, exists, nil
	}
	matched, ok := matchGammaRecord(rec, t)
	if ok && gammaSessionKeys[key] {
		return matched.Percent, true, false, nil
	}
	delete(gammaSessionKeys, key)
	return 100, false, ok || !sameGamma(t, rec.Base), nil

}

// Use a retained baseline only if the live table is still ours.
func gammaBaseline(p, key string, current gammaTable) (gammaTable, int, bool) {
	if rec, ok := matchingGamma(p, key, current); ok {
		return rec.Base, rec.Percent, true
	}
	return current, 100, false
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
	// External changes are authoritative. An explicit new command uses the
	// current table as its baseline; a read or lease check never applies it.

	base, prior, owned := current, 100, false
	if gammaSessionKeys[key] {
		base, prior, owned = gammaBaseline(p, key, current)
	}
	if !owned {
		delete(gammaSessionKeys, key)
	}
	if !owned && v == 100 {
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

	// Recheck identity and current table immediately before the mutation.
	id2, key2, now, e := mainGamma()
	if e != nil || id2 != id || key2 != key || !sameGamma(current, now) {
		return errors.New("display changed before dimming")
	}
	if e = writeJSON(p, gammaRecord{Identity: key, Base: base, Applied: target, Percent: v, PriorPercent: prior}); e != nil {
		return e
	}

	// Even a failed native write may have side effects. Keep the existing
	// process alive from this point; do not let OS exit reset another app.
	gammaSessionLease.Store(true)
	gammaSessionKeys[key] = true
	if rc := gamma.set(id, uint32(len(target.R)), &target.R[0], &target.G[0], &target.B[0]); rc != 0 {
		return fmt.Errorf("gamma write failed: %d", rc)
	}
	actual, e := readGamma(id)
	if e != nil || !sameGamma(actual, target) {
		return errors.New("software dimming readback did not match")
	}
	if v == 100 {
		delete(gammaSessionKeys, key)
		if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
			return e
		}
		_ = os.Remove(filepath.Dir(p))
	}
	return nil
}

// A separate CLI process cannot establish ownership after the agent has
// stopped. Never write a color table during uninstall. Only discard private
// metadata; macOS may already have restored the system table on process exit.
func restoreOwnedBrightness() error {
	folder, e := gammaFolder()
	if e != nil {
		return e
	}
	return os.RemoveAll(folder)
}

// A gamma writer exiting can reset even another application's later table.
// This was reproduced on the actual Mac. Retain the single existing worker
// after any native gamma write until an explicit service stop/login end.
// Hardware-only and read-only sessions retain normal socket-activated idle
// exit. No polling, gamma writes, or power assertions are added by this lease.
func (a *agent) displayLeasePending(_ time.Time) bool {
	return a.remote == nil && gammaSessionLease.Load()
}
