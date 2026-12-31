/*****************************************************************************
 *
 * This MobilityDB code is provided under The PostgreSQL License.
 * Copyright (c) 2020-2026, Université libre de Bruxelles and MobilityDB
 * contributors
 *
 * Permission to use, copy, modify, and distribute this software and its
 * documentation for any purpose, without fee, and without a written
 * agreement is hereby granted, provided that the above copyright notice and
 * this paragraph and the following two paragraphs appear in all copies.
 *
 * IN NO EVENT SHALL UNIVERSITE LIBRE DE BRUXELLES BE LIABLE TO ANY PARTY FOR
 * DIRECT, INDIRECT, SPECIAL, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, INCLUDING
 * LOST PROFITS, ARISING OUT OF THE USE OF THIS SOFTWARE AND ITS DOCUMENTATION,
 * EVEN IF UNIVERSITE LIBRE DE BRUXELLES HAS BEEN ADVISED OF THE POSSIBILITY
 * OF SUCH DAMAGE.
 *
 * UNIVERSITE LIBRE DE BRUXELLES SPECIFICALLY DISCLAIMS ANY WARRANTIES,
 * INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY
 * AND FITNESS FOR A PARTICULAR PURPOSE. THE SOFTWARE PROVIDED HEREUNDER IS ON
 * AN "AS IS" BASIS, AND UNIVERSITE LIBRE DE BRUXELLES HAS NO OBLIGATIONS TO
 * PROVIDE MAINTENANCE, SUPPORT, UPDATES, ENHANCEMENTS, OR MODIFICATIONS.
 *
 *****************************************************************************/

package types

import (
	"fmt"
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

// TestArrayElementsAreReleasedOnce reads #freed, as
// #TestUnreachableValuesAreReleased does, over the spans a MEOS array answers:
// TakeSpanArray copies each by span_copy before it frees the array, so each
// span keeps its value and its owner releases it once, by meos_free, as it
// releases every span MEOS answers.
func TestArrayElementsAreReleasedOnce(t *testing.T) {
	const n = 100
	before := freed.Load()
	for i := 0; i < n; i++ {
		s, err := FloatSpanFromText("[0, 4)")
		if err != nil {
			t.Fatal(err)
		}
		bins, err := s.Bins(1, 0, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(bins) != 4 {
			t.Fatalf("%d bins, want 4", len(bins))
		}
		if text, _ := Cast[FloatSpan](bins[3]).AsText(1); text != "[3, 4)" {
			t.Fatalf("the last bin reads %s, want [3, 4)", text)
		}
	}
	// Each span read, then its four bins.
	if got := releasedAtLeast(before, 5*n); got != 5*n {
		t.Fatalf("%d spans and their bins released %d values, want %d", n, got, 5*n)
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

// releasedAtLeast collects until #freed has grown by n since before, or ten
// seconds pass, and answers how much it grew: the wait
// #TestUnreachableValuesAreReleased and #TestCastSharesTheValue write inline.
func releasedAtLeast(before, n uint64) uint64 {
	deadline := time.Now().Add(10 * time.Second)
	for freed.Load()-before < n && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	return freed.Load() - before
}

// TestCursorKeepsItsTree reads #freed: rtree_nn_cursor_open stores the tree in
// the cursor (`params[].ownership` borrowed), so the cursor's owner holds the
// tree's (#keepAlive). The tree, unreachable but through the cursor, outlives
// the collections that release the spans, and the cursor still walks it.
func TestCursorKeepsItsTree(t *testing.T) {
	before := freed.Load()
	cursor := func() *RTreeNNCursor {
		tree, err := RTreeCreateIntspan()
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 3; i++ {
			s, err := IntSpanFromText(fmt.Sprintf("[%d, %d)", i, i+1))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tree.InsertSpan(&s.Span, int64(i+1)); err != nil {
				t.Fatal(err)
			}
			runtime.KeepAlive(s)
		}
		q, err := IntSpanFromText("[0, 1)")
		if err != nil {
			t.Fatal(err)
		}
		c, err := RTreeNNCursorOpenSpan(tree, &q.Span)
		if err != nil {
			t.Fatal(err)
		}
		runtime.KeepAlive(q)
		return c
	}()
	// The three spans and the query, each once; not the tree.
	if got := releasedAtLeast(before, 4); got != 4 {
		t.Fatalf("%d values released before the cursor closes, want 4", got)
	}
	for want := int64(1); want <= 2; want++ {
		next, found, err := cursor.Next()
		if err != nil || !found || next.ID != want {
			t.Fatalf("cursor answered %d (found %v, %v), want %d", next.ID, found, err, want)
		}
	}
	cursor.Free()
	// The cursor, then the tree it held.
	if got := releasedAtLeast(before, 6); got != 6 {
		t.Fatalf("%d values released after the cursor closes, want 6", got)
	}
}

// TestAppendGivesUpTheSequence reads #freed: the answer of
// temporal_append_tinstant replaces the sequence it is handed
// (`params[].ownership` replaced), so the sequence's owner gives it up
// (#giveUp) and only the instant and the answer are released, once each.
func TestAppendGivesUpTheSequence(t *testing.T) {
	const n = 100
	before := freed.Load()
	for i := 0; i < n; i++ {
		seq, err := TFloatFromText("[1@2022-10-01, 2@2022-10-02]")
		if err != nil {
			t.Fatal(err)
		}
		inst, err := TFloatFromText("5@2022-10-03")
		if err != nil {
			t.Fatal(err)
		}
		appended, err := seq.AppendTinstant(&inst.Temporal, "linear", 0, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		if seq.Pointer() != nil {
			t.Fatal("a replaced sequence still holds its pointer")
		}
		if k, _ := appended.NumInstants(); k != 3 {
			t.Fatalf("appended %d instants, want 3", k)
		}
	}
	if got := releasedAtLeast(before, 2*n); got != 2*n {
		t.Fatalf("%d appends released %d values, want %d", n, got, 2*n)
	}
}

// TestAppendLeavesTheSequence reads #freed: temporal_append_tinstant takes the
// sequence it is handed only with expand true (`params[].ownershipWhen`), so with
// expand false the sequence keeps its value, and the sequence, the instant and
// the answer are released, once each.
func TestAppendLeavesTheSequence(t *testing.T) {
	const n = 100
	before := freed.Load()
	for i := 0; i < n; i++ {
		seq, err := TFloatFromText("[1@2022-10-01, 2@2022-10-02]")
		if err != nil {
			t.Fatal(err)
		}
		inst, err := TFloatFromText("5@2022-10-03")
		if err != nil {
			t.Fatal(err)
		}
		appended, err := seq.AppendTinstant(&inst.Temporal, "linear", 0, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		if k, _ := appended.NumInstants(); k != 3 {
			t.Fatalf("appended %d instants, want 3", k)
		}
		if k, err := seq.NumInstants(); err != nil || k != 2 {
			t.Fatalf("the sequence appended to holds %d instants (%v), want 2", k, err)
		}
	}
	if got := releasedAtLeast(before, 3*n); got != 3*n {
		t.Fatalf("%d appends released %d values, want %d", n, got, 3*n)
	}
}

// TestStatisticsAreReleasedOnce reads #freed, as #TestFreeReleasesOnce does, over
// the statistics of an array of points, which the function made for them
// releases, by Free or by the collector.
func TestStatisticsAreReleasedOnce(t *testing.T) {
	const n = 100
	var temps []*Temporal
	for k := 0; k < 100; k++ {
		p, err := TGeomPointFromText(fmt.Sprintf("Point(%d %d)@2000-01-01", k, k))
		if err != nil {
			t.Fatal(err)
		}
		temps = append(temps, &p.Temporal)
	}
	before := freed.Load()
	for i := 0; i < n; i++ {
		stats, err := NDStatsMake(temps, 100)
		if err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 {
			stats.Free()
		}
	}
	got := releasedAtLeast(before, n)
	runtime.KeepAlive(temps)
	if got != n {
		t.Fatalf("%d statistics released %d values, want %d", n, got, n)
	}
}
