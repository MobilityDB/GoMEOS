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

// The arrays MEOS fills beside the array it answers, the fields of one record
// (#record_of of tools/objectgen.py), as #ExampleTInt_Unnest of
// example_rows_test.go reads the ones that are columns of rows.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

// The x, the y and the z coordinates and the timestamps of the instants, in
// microseconds from 2000-01-01. A point without Z has no z coordinates.
func ExampleTPoint_Coords() {
	for _, s := range []string{
		"[Point(1 2)@2000-01-01, Point(3 4)@2000-01-02]",
		"[Point Z(1 2 3)@2000-01-01, Point Z(4 5 6)@2000-01-02]",
	} {
		t, _ := types.TGeomPointFromText(s)
		coords, err := t.Coords()
		fmt.Println(coords.Xcoords, coords.Ycoords, coords.Zcoords, coords.Times, err)
	}
	// Output:
	// [1 3] [2 4] [] [0 86400000000] <nil>
	// [1 4] [2 5] [3 6] [0 86400000000] <nil>
}

// The values of the pixels, row by row, a pixel of no data nil unless the nodata
// value is asked for.
func ExampleRaster_DumpValues() {
	empty, _ := types.RasterMakeEmpty(2, 1, 0, 1, 1, -1, 0, 0, 3857)
	band, _ := empty.AddBand(1, "64BF", 5, -1, true)
	value := 7.0
	rast, _ := band.SetValues(1, 1, 1, [][]*float64{{&value, nil}}, nil, false)
	for _, excludeNodata := range []bool{true, false} {
		values, err := rast.DumpValues(1, excludeNodata)
		for _, v := range values {
			if v == nil {
				fmt.Print("nil ")
			} else {
				fmt.Print(*v, " ")
			}
		}
		fmt.Println(err)
	}
	// Output:
	// 7 nil <nil>
	// 7 -1 <nil>
}

// The values of the cells of the histogram of 100 points at (k, k) sum to their number,
// and each row holds the box of a cell of its own.
func ExampleNDStats_Histogram() {
	var temps []*types.Temporal
	for k := 0; k < 100; k++ {
		t, _ := types.TGeomPointFromText(fmt.Sprintf("Point(%d %d)@2000-01-01", k, k))
		temps = append(temps, &t.Temporal)
	}
	stats, _ := types.NDStatsMake(temps, 100)
	cells, err := stats.Histogram()
	total, boxes := 0.0, map[string]bool{}
	for _, c := range cells {
		total += c.Value
		boxes[c.Cell.String()] = true
	}
	fmt.Printf("%v %.6f %v\n", len(boxes) == len(cells), total, err)
	// Output:
	// true 100.000000 <nil>
}
