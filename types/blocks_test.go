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

func pixel(v float64) *float64 { return &v }

func flag(v bool) *bool { return &v }

func grid(t *testing.T, initial float64) *Raster {
	t.Helper()
	empty, err := RasterMakeEmpty(3, 2, 0, 2, 1, -1, 0, 0, 3857)
	if err != nil {
		t.Fatal(err)
	}
	r, err := empty.AddBand(1, "64BF", initial, -1, true)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The value of each pixel holding one, by its column and its row.
func pixels(t *testing.T, r *Raster) map[[2]int]float64 {
	t.Helper()
	points, err := r.PixelAsPoints(1, true)
	if err != nil {
		t.Fatal(err)
	}
	out := map[[2]int]float64{}
	for _, p := range points {
		out[[2]int{int(p.X), int(p.Y)}] = p.Val
	}
	return out
}

// A block sets its pixels row by row, and a nil element is a pixel without data.
func TestBlockSetsItsPixels(t *testing.T) {
	set, err := grid(t, 0).SetValues(1, 1, 1, [][]*float64{
		{pixel(1.5), nil, pixel(3.5)},
		{pixel(4.5), pixel(5.5), pixel(6.5)},
	}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	got := pixels(t, set)
	if _, held := got[[2]int{2, 1}]; held || len(got) != 5 {
		t.Fatalf("the pixels holding data are %v", got)
	}
	if got[[2]int{3, 1}] != 3.5 || got[[2]int{1, 2}] != 4.5 {
		t.Fatalf("the block is laid out as %v", got)
	}
}

// A pixel the block leaves unset keeps its value, and a nil flag sets its pixel.
func TestBlockLeavesPixelsUnset(t *testing.T) {
	set, err := grid(t, 7).SetValues(1, 1, 1, [][]*float64{
		{pixel(1), pixel(2), pixel(3)},
		{pixel(4), pixel(5), pixel(6)},
	}, [][]*bool{
		{nil, flag(true), flag(false)},
		{flag(false), nil, flag(true)},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	got := pixels(t, set)
	want := map[[2]int]float64{{1, 1}: 1, {2, 1}: 7, {3, 1}: 3, {1, 2}: 4, {2, 2}: 5, {3, 2}: 7}
	for at, v := range want {
		if got[at] != v {
			t.Errorf("pixel %v holds %v, want %v", at, got[at], v)
		}
	}
}

// A block has rows of one length, one or more.
func TestBlockOfUnevenRowsIsRefused(t *testing.T) {
	r := grid(t, 0)
	for _, block := range [][][]*float64{nil, {}, {{}}, {{pixel(1), pixel(2)}, {pixel(3)}}} {
		if _, err := r.SetValues(1, 1, 1, block, nil, false); err == nil || !strings.Contains(err.Error(), "values") {
			t.Errorf("the block %v answers %v", block, err)
		}
	}
}

func dimensions(interpretation string) []functions.PCDimensionSpec {
	about := "a coordinate"
	return []functions.PCDimensionSpec{
		{Name: "X", Description: &about, Position: 1, Interpretation: interpretation, Scale: 0.01, Active: true},
		{Name: "Y", Position: 2, Interpretation: interpretation, Scale: 0.01, Active: true},
		{Name: "Z", Position: 3, Interpretation: interpretation, Scale: 0.01, Active: true},
	}
}

// A schema registered from its dimensions states them, read back after the strings
// the call passes are freed.
func TestSchemaOfItsDimensions(t *testing.T) {
	const pcid = 9101
	if done, err := PCSchemaRegisterDims(pcid, 4326, "none", dimensions("int32_t")); err != nil || !done {
		t.Fatalf("the registration answers %v, %v", done, err)
	}
	xml, err := functions.MeosPcSchemaXml(pcid)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"<pc:position>3</pc:position>", "<pc:name>Z</pc:name>",
		"<pc:interpretation>int32_t</pc:interpretation>", "<pc:scale>0.01</pc:scale>", "a coordinate"} {
		if !strings.Contains(xml, part) {
			t.Errorf("the schema states no %s", part)
		}
	}
	if _, err := PCSchemaFromDims(9103, 0, nil, dimensions("nonsense")); err == nil {
		t.Error("a dimension of an unknown interpretation is accepted")
	}
}
