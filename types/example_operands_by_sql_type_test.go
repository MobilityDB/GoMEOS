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

// The overloads of an operator whose operands have one Go type take the class
// their SQL signatures state, so each is a case of its own: TBox's Contains
// takes a number span as a *Span and a time span as a *TsTzSpan, and Geometry's
// TIntersects a temporal circular buffer as a *TCBuffer beside the *Temporal of
// a temporal geometry (#typed_by_sql of tools/objectgen.py). The values are
// those MobilityDB's SQL functions answer for the same arguments.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTBox_Contains() {
	b, _ := types.TBoxFromText("TBOXINT XT([1, 10),[2000-01-01, 2000-01-10])")
	values, _ := types.IntSpanFromText("[2, 5)")
	inside, _ := types.TsTzSpanFromText("[2000-01-02, 2000-01-03]")
	outside, _ := types.TsTzSpanFromText("[2001-01-01, 2001-01-02]")
	fmt.Println(b.Contains(&values.Span))
	fmt.Println(b.Contains(inside))
	fmt.Println(b.Contains(outside))
	// Output:
	// true <nil>
	// true <nil>
	// false <nil>
}

func ExampleGeometry_TIntersects() {
	g, _ := types.GeometryFromText("Polygon((0 0,0 2,2 2,2 0,0 0))")
	cb, _ := types.TCBufferFromText(
		"[Cbuffer(Point(1 1),0.5)@2000-01-01, Cbuffer(Point(1 1),0.5)@2000-01-02]")
	r, _ := g.TIntersects(cb)
	fmt.Println(text(r.AsText(15)))
	// Output:
	// {[t@2000-01-01 00:00:00+00, t@2000-01-02 00:00:00+00]}
}
