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
	"strings"
	"testing"

	"github.com/MobilityDB/GoMEOS/functions"
)

func intSpans(t *testing.T, texts ...string) []*Span {
	t.Helper()
	out := make([]*Span, len(texts))
	for i, text := range texts {
		s, err := IntSpanFromText(text)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = &s.Span
	}
	return out
}

// A load takes one box for each id, and the searches answer the ids it loads.
func TestLoadTakesOneBoxForEachID(t *testing.T) {
	tree, err := RTreeCreateIntspan()
	if err != nil {
		t.Fatal(err)
	}
	boxes := intSpans(t, "[0, 1)", "[1, 2)", "[2, 3)")
	if _, err := tree.LoadSpan(boxes, []int64{10, 20, 40}); err != nil {
		t.Fatal(err)
	}
	found, err := MeosArrayCreateIndexResult()
	if err != nil {
		t.Fatal(err)
	}
	n, err := tree.SearchSpan("overlaps", intSpans(t, "[1, 3)")[0], found)
	if err != nil {
		t.Fatal(err)
	}
	sum := int64(0)
	for i := 0; i < n; i++ {
		id, _, err := found.ID(i)
		if err != nil {
			t.Fatal(err)
		}
		sum += id
	}
	if n != 2 || sum != 20+40 {
		t.Fatalf("the search finds %d ids adding up to %d, want 2 and 60", n, sum)
	}
	if err := found.Destroy(); err != nil {
		t.Fatal(err)
	}
}

// Arrays MEOS reads in step hold the same number of elements.
func TestArraysReadInStep(t *testing.T) {
	tree, err := RTreeCreateIntspan()
	if err != nil {
		t.Fatal(err)
	}
	_, loaded := tree.LoadSpan(intSpans(t, "[0, 1)"), []int64{1, 2})
	one := "1"
	_, built := JsonbMakeTwoArg([]string{"a", "b"}, []*string{&one})
	_, placed := TPointMakeCoords([]float64{1, 2}, []float64{1, 2}, []float64{1},
		[]int64{0, 1000000}, 0, false, true, true, "linear", true)
	for _, err := range []error{loaded, built, placed} {
		if err == nil || !strings.Contains(err.Error(), "read in step") {
			t.Errorf("arrays of different lengths answer %v", err)
		}
	}
}

// A nil element of a slice is refused, as #TestArraysReadInStep refuses slices
// of different lengths: MobilityDB refuses a NULL element of an array.
func TestNilElementIsRefused(t *testing.T) {
	point, err := GeoFromText("POINT(1 1)", 0)
	if err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"collect": func() error { _, err := GeoCollectGarray([]*Geo{point, nil}); return err },
		"cluster": func() error { _, err := GeoClusterDBSCAN([]*Geo{point, nil}, 1, 1); return err },
		"spans":   func() error { _, err := SpanSetMake([]*Span{intSpans(t, "[0, 1)")[0], nil}); return err },
	} {
		t.Run(name, func(t *testing.T) {
			err := call()
			if err == nil || !strings.Contains(err.Error(), "null array element not allowed in this context") {
				t.Errorf("a nil element answers %v", err)
			}
		})
	}
}

// A nil argument or receiver is a NULL, as #TestNilElementIsRefused has a nil element:
// MEOS answers its error for a value it needs, and reads the argument of Merge.
func TestNilArgumentIsPassedAsNull(t *testing.T) {
	temp, err := TIntFromText("1@2001-01-01")
	if err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"argument": func() error { _, err := temp.Eq(nil); return err },
		"receiver": func() error { _, err := (*Temporal)(nil).NumInstants(); return err },
	} {
		t.Run(name, func(t *testing.T) {
			if err := call(); err == nil || !strings.Contains(err.Error(), "error 10") {
				t.Errorf("a nil value answers %v", err)
			}
		})
	}
	merged, err := temp.Merge(nil)
	if err != nil {
		t.Fatal(err)
	}
	if same, err := merged.Eq(&temp.Temporal); err != nil || !same {
		t.Errorf("merged with nil, the value answers %v, %v", same, err)
	}
}

// A point sequence is made of its coordinates, with or without the third.
func TestCoordinatesWithAndWithoutZ(t *testing.T) {
	x, y, times := []float64{1, 2}, []float64{3, 5}, []int64{0, 1000000}
	for _, z := range [][]float64{nil, {7, 8}} {
		seq, err := TPointMakeCoords(x, y, z, times, 0, false, true, true, "linear", true)
		if err != nil {
			t.Fatal(err)
		}
		text, err := functions.TspatialAsText(functions.TemporalFromPointer(seq.Pointer()), 1)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(text, "POINT"); n != 2 || strings.Contains(text, " Z") != (z != nil) {
			t.Fatalf("the coordinates make %s", text)
		}
	}
}

// A set and a span set are made of a slice of their values.
func TestSetsOfASlice(t *testing.T) {
	floats, err := FloatSetMake([]float64{1.5, 2.5, 4})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := floats.NumValues(); err != nil || n != 3 {
		t.Fatalf("the set holds %d values (%v), want 3", n, err)
	}
	spans, err := SpanSetMake(intSpans(t, "[0, 1)", "[4, 6)"))
	if err != nil {
		t.Fatal(err)
	}
	if n, err := spans.NumSpans(); err != nil || n != 2 {
		t.Fatalf("the span set holds %d spans (%v), want 2", n, err)
	}
}
