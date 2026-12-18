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

// An aggregate several transitions serve under one name, one per type of its
// values (tsum is tint_tsum_transfn over tint and tfloat_tsum_transfn over
// tfloat), is a function of each value's class: the catalog names that class by
// the SQL type of the aggregate's values, the prefix of its leaf of the lattice.
// Each answer is the one MobilityDB's 040_temporal_aggfuncs test states for the
// same values, as #Example_rasterAggregates of example_aggregates_test.go states
// the raster aggregates'.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

func Example_temporalAggregateOverloads() {
	f := func(s string) *types.TFloat { v, _ := types.TFloatFromText(s); return v }
	i := func(s string) *types.TInt { v, _ := types.TIntFromText(s); return v }
	text := func(t *types.Temporal) string {
		if t == nil {
			return "<nil>"
		}
		s, _ := t.AsText(15)
		return s
	}

	sum, err := types.TFloatTSum([]*types.TFloat{
		f("[1@2001-01-01, 2@2001-01-03, 1@2001-01-05, 2@2001-01-07]"),
		f("[3@2001-01-02, 4@2001-01-06]"),
	})
	expected := f("{[1@2001-01-01, 1.5@2001-01-02), " +
		"[4.5@2001-01-02, 5.25@2001-01-03, 4.75@2001-01-05, 5.5@2001-01-06], " +
		"(1.5@2001-01-06, 2@2001-01-07]}")
	fmt.Println(text(sum) == text(&expected.Temporal), err)

	min, err := types.TIntTMinAgg([]*types.TInt{i("1@2001-01-01")})
	fmt.Println(text(min) == text(&i("{1@2001-01-01}").Temporal), err)

	none, err := types.TIntTMinAgg(nil)
	fmt.Println(none == nil, err)
	// Output:
	// true <nil>
	// true <nil>
	// true <nil>
}
