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

package functions_test

// A nil handle passes NULL to MEOS, which answers its error for an argument it
// needs and reads the argument of #TemporalMerge, whose NULL has a meaning.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
)

func ExampleTemporalNumInstants_nil() {
	_, err := functions.TemporalNumInstants(nil)
	fmt.Println(err)

	temp, err := functions.TintIn("1@2001-01-01")
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err = functions.TemporalEq(temp, nil)
	fmt.Println(err)

	merged, err := functions.TemporalMerge(temp, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	same, err := functions.TemporalEq(merged, temp)
	fmt.Println(same, err)
	// Output:
	// meos: error 10
	// meos: error 10
	// true <nil>
}
