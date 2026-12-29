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

package types_test

// The rows a function answers, read by the object layer (#rows_body of
// tools/objectgen.py) as every binding reads them: a slice of records, one a
// row, its fields the columns the catalog states, in their order, the record
// named after the SQL type of the row, else after the function. Each answer is
// the one MobilityDB's SQL function gives for the same arguments, as
// #Example_intervalArgument of example_interval_argument_test.go states the
// window aggregates'.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTInt_Unnest() {
	t, _ := types.TIntFromText("[1@2000-01-01, 2@2000-01-02, 1@2000-01-03]")
	rows, err := t.Unnest()
	for _, r := range rows {
		fmt.Println(r.Value, text(r.Time.AsText(15)))
	}
	fmt.Println(err)
	// Output:
	// 1 {[2000-01-01 00:00:00+00, 2000-01-02 00:00:00+00), [2000-01-03 00:00:00+00, 2000-01-03 00:00:00+00]}
	// 2 {[2000-01-02 00:00:00+00, 2000-01-03 00:00:00+00)}
	// <nil>
}

func ExampleTGeometry_Unnest() {
	t, _ := types.TGeometryFromText("{Point(1 1)@2000-01-01, Point(2 2)@2000-01-02}")
	rows, err := t.Unnest()
	for _, r := range rows {
		fmt.Println(text(r.Value.AsText(6)))
	}
	fmt.Println(err)
	// Output:
	// POINT(1 1)
	// POINT(2 2)
	// <nil>
}

// The bins of a day from the origin 2000-01-01: the third holds the last instant
// alone; each bin starts at its time, in microseconds from the origin.
func ExampleTFloat_TimeSplit() {
	t, _ := types.TFloatFromText("[1@2000-01-01, 2@2000-01-02, 3@2000-01-03]")
	day, _ := functions.IntervalIn("1 day", -1)
	rows, err := t.TimeSplit(day, 0, true, "UTC")
	for _, r := range rows {
		fmt.Println(r.Time, text(r.Temp.AsText(15)))
	}
	fmt.Println(err)
	// Output:
	// 0 [1@2000-01-01 00:00:00+00, 2@2000-01-02 00:00:00+00)
	// 86400000000 [2@2000-01-02 00:00:00+00, 3@2000-01-03 00:00:00+00)
	// 172800000000 [3@2000-01-03 00:00:00+00]
	// <nil>
}

// The statistics of three spans of 1, 2 and 4: the histogram of their lengths, in
// order, also once read back from their bytes.
func ExampleSpanStatsMake() {
	var spans []*types.Span
	for _, text := range []string{"[1, 2)", "[5, 9)", "[2, 4)"} {
		s, _ := types.FloatSpanFromText(text)
		spans = append(spans, &s.Span)
	}
	stats, _ := types.SpanStatsMake(spans, 10)
	fmt.Println(types.SpanStatsLengths(stats))
	bytes, _ := types.SpanStatsSerialize(stats)
	read, _ := types.SpanStatsDeserialize(bytes)
	fmt.Println(types.SpanStatsLengths(read))
	fmt.Println(types.SpanStatsFree(read), types.SpanStatsFree(stats))
	// Output:
	// [1 2 4] <nil>
	// [1 2 4] <nil>
	// <nil> <nil>
}

func ExampleJsonb_Each() {
	jb, _ := types.JsonbFromText(`{"a": 1, "b": "x"}`, false)
	rows, err := jb.Each()
	for _, r := range rows {
		fmt.Println(text(r.Value.AsText()))
	}
	texts, _ := jb.EachText()
	fmt.Println(texts, err)
	// Output:
	// 1
	// "x"
	// [{a 1} {b x}] <nil>
}

// MobilityDB's 025_temporal_tile regression: the value tiles of the box, numbered
// from one, each a box of the values alone.
func ExampleTBox_ValueTilesInt() {
	box, _ := types.TBoxFromText("TBOXINT XT([15, 25],[2001-01-15, 2001-01-25])")
	tiles, err := box.ValueTilesInt(2, 0, true)
	for _, r := range tiles[:3] {
		fmt.Println(r.Index, text(r.Tile.AsText(15)))
	}
	fmt.Println(len(tiles), err)
	// Output:
	// 1 TBOXINT X([14, 16))
	// 2 TBOXINT X([16, 18))
	// 3 TBOXINT X([18, 20))
	// 6 <nil>
}

func ExamplePose_Quaternion() {
	pose, _ := types.PoseFromText("Pose(Point(1 1), 0)")
	fmt.Println(pose.Quaternion())
	// Output:
	// {1 0 0 0} true <nil>
}

// The tile geometry of a trip with the time of each of its vertices, in seconds
// from the Unix epoch.
func ExampleTPoint_AsMVTGeom() {
	t, _ := types.TGeomPointFromText("[Point(1 1)@2000-01-01, Point(2 2)@2000-01-02, Point(3 3)@2000-01-03]")
	bounds, _ := types.STBoxFromText("STBOX XT(((0,0),(10,10)),[2000-01-01, 2000-01-04])")
	row, ok, err := t.AsMVTGeom(bounds, 4096, 0, true, true)
	fmt.Println(text(row.Geom.AsText(0)), row.Times, ok, err)
	// Output:
	// LINESTRING(410 3686,1229 2867) [946684800 946857600] true <nil>
}
