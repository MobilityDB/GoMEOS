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

// A handle the flat layer declares for a structure no model class wraps, an
// interval, is taken and answered as that handle, `*functions.Interval`, built
// by the flat layer's reader (`functions.IntervalIn`), as an `unsafe.Pointer`
// passes through. The window aggregates take one: each answer is the one
// MobilityDB's 042_temporal_waggfuncs test states for the same values, as
// #Example_temporalAggregateOverloads of example_aggregate_overloads_test.go
// states the aggregates'.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func Example_intervalArgument() {
	i := func(s string) *types.TInt { v, _ := types.TIntFromText(s); return v }
	text := func(t *types.Temporal) string {
		if t == nil {
			return "<nil>"
		}
		s, _ := t.AsText(15)
		return s
	}
	window, err := functions.IntervalIn("5 minutes", -1)
	fmt.Println(err)

	wmin, err := types.TIntWMin([]*types.TInt{i("1@2001-01-01")}, window)
	expected := i("{[1@2001-01-01, 1@2001-01-01 00:05:00]}")
	fmt.Println(text(wmin) == text(&expected.Temporal), err)

	none, err := types.TIntWMin(nil, window)
	fmt.Println(none == nil, err)
	// Output:
	// <nil>
	// true <nil>
	// true <nil>
}
