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

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

// The method of a readable name calls the function of the member it spells out:
// EverLessThan answers as ELessThan, AlwaysLessThan as ALessThan, as the example
// #ExampleTemporal_EEqual reads EEqual.
func ExampleTFloat_EverLessThan() {
	seq, _ := types.TFloatFromText("[1@2022-10-01, 3@2022-10-03]")
	short, _, _ := seq.ELessThan(2.0)
	ever, _, _ := seq.EverLessThan(2.0)
	always, _, _ := seq.AlwaysLessThan(2.0)
	fmt.Println(short == ever, ever, always)
	// Output:
	// true 1 0
}

// TemporalEqual answers as TEqual, as the example #ExampleTBool_TEqual_temporal reads it.
func ExampleTBool_TemporalEqual() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	res, _ := seq.TemporalEqual(&inst.Temporal)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// f@2022-10-01 00:00:00+00
}
