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

// A text crosses the generated package as a string, and the wrapper releases
// every C value it makes on the way: the text it hands MEOS and the C string it
// is made from (cText), and the text MEOS answers, alone or through an
// out-parameter, with the string made of it (goText). Each path runs a thousand
// times on fresh values, so a release of a value still in use, or of one twice,
// fails the run.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
)

func ExampleTextCat_released() {
	var s string
	var err error
	for i := 0; i < 1000; i++ {
		s, err = functions.TextCat(fmt.Sprint("a", i), "b")
	}
	fmt.Println(s, err)
	// Output:
	// a999b <nil>
}

func ExampleTtextValueAtTimestamptz_released() {
	temp, err := functions.TtextIn(`["a"@2001-01-01, "b"@2001-01-02]`)
	if err != nil {
		fmt.Println(err)
		return
	}
	t, _ := functions.TimestamptzIn("2001-01-02", -1)
	var start, at string
	var found bool
	for i := 0; i < 1000; i++ {
		start, _ = functions.TtextStartValue(temp)
		found, at, err = functions.TtextValueAtTimestamptz(temp, t, true)
	}
	fmt.Println(start, found, at, err)
	// Output:
	// a true b <nil>
}
