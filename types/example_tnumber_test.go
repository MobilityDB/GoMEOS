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

// The temporal floats and the operations every temporal number has: a temporal
// float built over the time of another temporal value, its conversion to a
// temporal integer, its values, its value at a timestamp, its value and time
// extents and its integral and time-weighted average. Each value is read from its
// text, as #ExampleTGeomPointFromText of example_types_io_test.go reads a temporal
// point.

import (
	"fmt"
	"time"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

const tfloatSeq = "{1.2@2022-10-01, 2.3@2022-10-02,3.4@2022-10-03}"

func ExampleTFloatFromBaseTemp() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,TRUE@2022-10-03}")
	res, _ := types.TFloatFromBaseTemp(2, &seq.Temporal)
	fmt.Println(text(res.AsText(10)))
	// Output:
	// {2@2022-10-01 00:00:00+00, 2@2022-10-02 00:00:00+00, 2@2022-10-03 00:00:00+00}
}

func ExampleTFloat_ToTint() {
	seq, _ := types.TFloatFromText(tfloatSeq)
	res, _ := seq.ToTint()
	fmt.Println(text(res.AsText(10)))
	// Output:
	// {1@2022-10-01 00:00:00+00, 2@2022-10-02 00:00:00+00, 3@2022-10-03 00:00:00+00}
}

func ExampleTFloat_Values() {
	seq, _ := types.TFloatFromText(tfloatSeq)
	fmt.Println(seq.Values())
	// Output:
	// [1.2 2.3 3.4] <nil>
}

func ExampleTFloat_ValueAtTimestamptz() {
	seq, _ := types.TFloatFromText(tfloatSeq)
	date, _ := time.Parse("2006-01-02", "2022-10-01")
	t, _ := functions.DatetimeToTimestamptz(date)
	fmt.Println(seq.ValueAtTimestamptz(t, true))
	// Output:
	// 1.2 true <nil>
}

func ExampleTNumber_ToSpan() {
	seq, _ := types.TFloatFromText(tfloatSeq)
	res, _ := seq.ToSpan()
	fmt.Println(text(res.AsText(10)))
	// Output:
	// [1.2, 3.4]
}

func ExampleTNumber_Valuespans() {
	seq, _ := types.TFloatFromText(tfloatSeq)
	res, _ := seq.Valuespans()
	fmt.Println(text(res.AsText(10)))
	// Output:
	// {[1.2, 1.2], [2.3, 2.3], [3.4, 3.4]}
}

func ExampleTNumber_ToTbox() {
	seq, _ := types.TFloatFromText(tfloatSeq)
	res, _ := seq.ToTbox()
	fmt.Println(text(res.AsText(10)))
	// Output:
	// TBOXFLOAT XT([1.2, 3.4],[2022-10-01 00:00:00+00, 2022-10-03 00:00:00+00])
}

func ExampleTNumber_Integral() {
	seq, _ := types.TFloatFromText(tfloatSeq)
	fmt.Println(seq.Integral())
	// Output:
	// 0 <nil>
}

func ExampleTNumber_TwAvg() {
	seq, _ := types.TFloatFromText(tfloatSeq)
	fmt.Println(seq.TwAvg())
	// Output:
	// 2.3000000000000003 <nil>
}
