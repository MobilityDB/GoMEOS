package types

import (
	"runtime"
	"testing"
	"time"
)

// TestUnreachableValuesAreReleased reads #freed, the count of values an owner
// released: a value nothing refers to any more is released once the collector
// finds it, as every value MEOS allocates must be, since the collector cannot
// see that memory.
func TestUnreachableValuesAreReleased(t *testing.T) {
	const n = 1000
	before := freed.Load()
	for i := 0; i < n; i++ {
		if _, err := TFloatFromText("[1@2022-10-01, 2@2022-10-02]"); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for freed.Load()-before < n && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	if got := freed.Load() - before; got < n {
		t.Fatalf("%d of %d unreachable values released", got, n)
	}
}

// TestFreeReleasesOnce reads #freed: Free releases the value at once, and a
// second Free, or the collector afterwards, releases nothing more.
func TestFreeReleasesOnce(t *testing.T) {
	v, err := TFloatFromText("[1@2022-10-01, 2@2022-10-02]")
	if err != nil {
		t.Fatal(err)
	}
	before := freed.Load()
	v.Free()
	v.Free()
	runtime.GC()
	if got := freed.Load() - before; got != 1 {
		t.Fatalf("Free twice released %d values, want 1", got)
	}
	if v.Pointer() != nil {
		t.Fatal("a freed value still holds its pointer")
	}
}

// TestCastSharesTheValue reads #freed: a value read as another class (#Cast)
// shares its MEOS value, so the two are released once, when neither is
// reachable, and never twice.
func TestCastSharesTheValue(t *testing.T) {
	const n = 1000
	before := freed.Load()
	for i := 0; i < n; i++ {
		v, err := TFloatFromText("[1@2022-10-01, 2@2022-10-02]")
		if err != nil {
			t.Fatal(err)
		}
		if Cast[Temporal](v).Pointer() != v.Pointer() {
			t.Fatal("a cast value holds another pointer")
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for freed.Load()-before < n && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	if got := freed.Load() - before; got != n {
		t.Fatalf("%d cast pairs released %d values, want %d", n, got, n)
	}
}
