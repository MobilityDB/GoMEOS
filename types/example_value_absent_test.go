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

// A temporal value holds nothing outside its own span, and MEOS says so by
// answering NULL. These examples pin what the methods do with that answer: an
// accessor reports absence through a second result and leaves the error free for
// a MEOS failure, and a restriction answers a nil value the caller can test rather
// than something to dereference. Each value is read from its text, as
// #ExampleTGeomPointFromText of example_types_io_test.go reads a temporal point.

import (
	"fmt"
	"time"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func outside() int64 {
	date, _ := time.Parse("2006-01-02", "2021-01-01")
	t, _ := functions.DatetimeToTimestamptz(date)
	return t
}

func ExampleTBool_ValueAtTimestamptz_absent() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02, TRUE@2022-10-03}")
	fmt.Println(seq.ValueAtTimestamptz(outside(), true))
	// Output:
	// false false <nil>
}

func ExampleTFloat_ValueAtTimestamptz_absent() {
	seq, _ := types.TFloatFromText("{1.2@2022-10-01, 2.3@2022-10-02, 3.4@2022-10-03}")
	fmt.Println(seq.ValueAtTimestamptz(outside(), true))
	// Output:
	// 0 false <nil>
}

func ExampleTemporal_AtTimestamptz_absent() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, TRUE@2022-10-03}")
	// Restricting to a moment the value does not cover leaves nothing, which
	// reaches Go as a nil Temporal rather than a handle onto nothing.
	res, err := seq.AtTimestamptz(outside())
	fmt.Println(res == nil, err)
	// Output:
	// true <nil>
}

func ExampleTemporal_AEqual_absent() {
	a, _ := types.TIntFromText("[1@2022-10-01, 1@2022-10-02]")
	b, _ := types.TIntFromText("[1@2023-10-01, 1@2023-10-02]")
	// Two values sharing no time answer neither always nor never equal: MEOS says
	// so by answering -1 (the catalog's shape.noAnswerTest `< 0`), which reaches Go
	// as a false second result, the error left free for a MEOS failure.
	fmt.Println(a.AEqual(&b.Temporal))
	// Over their shared time the answer is there.
	fmt.Println(a.AEqual(&a.Temporal))
	// Against a base value MEOS always answers (always_eq_tint_int states no
	// test), so the overload answers ok.
	fmt.Println(a.AEqual(1))
	// Output:
	// 0 false <nil>
	// 1 true <nil>
	// 1 true <nil>
}
