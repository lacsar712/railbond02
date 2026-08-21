package bond

// Regression for the nil-map panic described in bug177:
// "联锁旁路刚起来就要记区段 feed，NewBondBag 之后第一次 Set(up, …) 直接 panic"
//
// Root cause: NewBondBag returned &BondBag{} with an uninitialized (nil) feeds map.
// The first Set wrote to that nil map and panicked with
// "assignment to entry in nil map".

import "testing"

// TestBondBagFirstSetDoesNotPanic reproduces the bypass-startup path: a brand
// new bag, immediately fed the first "up" section feed. Before the fix this
// panicked on the very first Set.
func TestBondBagFirstSetDoesNotPanic(t *testing.T) {
	t.Parallel()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("first Set panicked: %v", r)
		}
	}()

	bag := NewBondBag()
	bag.Set("up", 12) // first write, the line that used to panic
	if got := bag.Get("up"); got != 12 {
		t.Fatalf("feed not stored: got %d want 12", got)
	}
}

// TestBondBagRoundTripBothSections covers up/dn sections, overwrite, and the
// zero-value-on-miss behaviour the interlocking bypass relies on.
func TestBondBagRoundTripBothSections(t *testing.T) {
	t.Parallel()

	bag := NewBondBag()
	bag.Set("up", 12)
	bag.Set("dn", 7)

	if got := bag.Get("up"); got != 12 {
		t.Fatalf("up: got %d want 12", got)
	}
	if got := bag.Get("dn"); got != 7 {
		t.Fatalf("dn: got %d want 7", got)
	}

	// Feed advances monotonically; overwrite must replace, not accumulate.
	bag.Set("up", 13)
	if got := bag.Get("up"); got != 13 {
		t.Fatalf("up overwrite: got %d want 13", got)
	}

	// Unknown section must read as zero (nil-map Get was always safe; lock it in).
	if got := bag.Get("nope"); got != 0 {
		t.Fatalf("unknown section: got %d want 0", got)
	}
}

// TestNewBondBagMapReady guards the constructor directly: the feeds map must be
// non-nil so that callers who Set without going through the test helper work.
func TestNewBondBagMapReady(t *testing.T) {
	t.Parallel()

	bag := NewBondBag()
	if bag == nil {
		t.Fatal("NewBondBag returned nil")
	}
	// A write must not panic; if the map were nil this panics.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Set on fresh bag panicked: %v", r)
		}
	}()
	bag.Set("up", 0)
}
