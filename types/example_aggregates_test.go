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

// An aggregate of the catalog's `aggregates` is a function of the class of its
// values, named after the class as every function of a class is: the
// transition threaded over the values from a NULL state, then the final
// function. Each answer is the one MobilityDB's 500_raster test states for the
// same tiles, as #Example_rasterMapAlgebra of example_operators_test.go builds
// its rasters.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

// The example of the manual: two 2x2 tiles of one 32BF band, the second one
// pixel east and one south of the first, holding 1 and 3.
func aggregateTiles() []*types.Raster {
	tile := func(x, y, v float64) *types.Raster {
		empty, _ := types.RasterMakeEmpty(2, 2, x, y, 1, -1, 0, 0, 3857)
		r, _ := empty.AddBand(1, "32BF", v, -9999, true)
		return r
	}
	return []*types.Raster{tile(0, 2, 1), tile(1, 1, 3)}
}

func Example_rasterAggregates() {
	stats, err := types.RasterSummaryStatsAgg(aggregateTiles(), 1, true)
	count, _ := stats.Count()
	sum, _, _ := stats.Sum()
	mean, _, _ := stats.Mean()
	stddev, _, _ := stats.Stddev()
	minimum, _, _ := stats.Min()
	maximum, _, _ := stats.Max()
	fmt.Println(count, sum, mean, stddev, minimum, maximum, err)

	// The union takes the mean where the tiles overlap, {{1,1,NULL},{1,2,3},
	// {NULL,3,3}}: seven pixels of value, summing to 14.
	mode := "MEAN"
	union, err := types.RasterRasterUnion(aggregateTiles(), 1, &mode)
	ustats, _ := types.RasterSummaryStatsAgg([]*types.Raster{union}, 1, true)
	ucount, _ := ustats.Count()
	usum, _, _ := ustats.Sum()
	umin, _, _ := ustats.Min()
	umax, _, _ := ustats.Max()
	fmt.Println(ucount, usum, umin, umax, err)

	// A nil value is a NULL row, which an aggregate skips.
	tiles := aggregateTiles()
	skipped, err := types.RasterSummaryStatsAgg([]*types.Raster{nil, tiles[0], nil, tiles[1]}, 1, true)
	scount, _ := skipped.Count()
	ssum, _, _ := skipped.Sum()
	fmt.Println(scount, ssum, err)

	none, err := types.RasterSummaryStatsAgg(nil, 1, true)
	fmt.Println(none == nil, err)
	// Output:
	// 8 16 2 1 1 3 <nil>
	// 7 14 1 3 <nil>
	// 8 16 <nil>
	// true <nil>
}
