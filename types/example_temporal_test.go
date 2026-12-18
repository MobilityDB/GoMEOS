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

// The operations every temporal value has: the ever comparison, which MEOS answers
// in three-valued logic, the temporal comparisons, and the WKB codecs. Each value
// is read from its text, as #ExampleTGeomPointFromText of example_types_io_test.go
// reads a temporal point.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTemporal_EEqual() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	res, ok, _ := seq.Temporal.EEqual(&inst.Temporal)
	fmt.Println(res == 1, ok)
	// Output:
	// false true
}

func ExampleTBool_TEqual_temporal() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	res, _ := seq.TEqual(&inst.Temporal)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// f@2022-10-01 00:00:00+00
}

func ExampleTBool_TNotEqual_temporal() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	res, _ := seq.TNotEqual(&inst.Temporal)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// t@2022-10-01 00:00:00+00
}

func ExampleTemporal_AsBinary() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	wkb, _ := seq.AsBinary(4)
	res, _ := types.TemporalFromBinary(wkb)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// {f@2022-10-01 00:00:00+00, f@2022-10-02 00:00:00+00, f@2022-10-03 00:00:00+00}
}

func ExampleTemporal_AsHexWKB() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	fmt.Println(text(seq.AsHexWKB(4)))
	// Output:
	// 011A000603000000030000E06E8FEC8C020000004046AD008D02000000A01DCB148D0200
}

// An interpolation is taken as SQL writes it, read by MEOS interptype_from_string.
func ExampleTemporal_SetInterp() {
	seq, _ := types.TFloatFromText("Interp=Step;[1@2022-10-01, 2@2022-10-02]")
	lin, _ := seq.SetInterp("linear")
	interp, _ := lin.Interp()
	fmt.Println(interp)
	// Output:
	// Linear
}

func ExampleTemporal_SetInterp_step() {
	seq, _ := types.TFloatFromText("[1@2022-10-01, 1@2022-10-02]")
	step, _ := seq.SetInterp("step")
	interp, _ := step.Interp()
	fmt.Println(interp)
	// Output:
	// Step
}

// A text MEOS does not name is an error, as MEOS reports it.
func ExampleTemporal_SetInterp_unknown() {
	seq, _ := types.TFloatFromText("[1@2022-10-01, 2@2022-10-02]")
	_, err := seq.SetInterp("curved")
	fmt.Println(err != nil)
	// Output:
	// true
}

// A class MEOS accepts as NULL takes nil, as #ExampleTemporal_SetInterp reads its value from
// text: a box of a value span and no time span.
func ExampleTBoxMake_nil() {
	x, _ := types.FloatSpanFromText("[1, 2]")
	box, _ := types.TBoxMake(&x.Span, nil)
	hasx, _ := box.HasX()
	hast, _ := box.HasT()
	fmt.Println(hasx, hast)
	// Output:
	// true false
}

// A value MEOS accepts as NULL takes nil: no gap bound on the appended instant.
func ExampleTemporal_AppendTinstant_nil() {
	seq, _ := types.TFloatFromText("[1@2022-10-01, 2@2022-10-02]")
	inst, _ := types.TFloatFromText("5@2022-10-03")
	appended, _ := seq.AppendTinstant(&inst.Temporal, "linear", 0, nil, false)
	n, _ := appended.NumInstants()
	fmt.Println(n)
	// Output:
	// 3
}

// A concrete class carries the instance members of its template subtype, an instant
// read from its text as #ExampleTemporal_SetInterp reads one: the timestamp of an
// instant is its start.
func ExampleTFloatInst_Timestamptz() {
	t, _ := types.TFloatFromText("1.5@2020-01-01")
	inst := types.Cast[types.TFloatInst](t)
	ts, _ := inst.Timestamptz()
	start, _ := t.StartTimestamptz()
	fmt.Println(ts == start)
	// Output:
	// true
}
