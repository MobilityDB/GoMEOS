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

// An operator whose first operand is a text is a function of Text taking the
// text first, as the class's other members on a text are (TextLower): the text
// crosses as a Go string, which no handle holds (#text_first of
// tools/objectgen.py). The values are those MobilityDB's SQL functions answer
// for the same arguments.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTextEEqual() {
	t, _ := types.TTextFromText(`["a"@2000-01-01, "b"@2000-01-02, "a"@2000-01-03]`)
	fmt.Println(types.TextEEqual("a", &t.Temporal))
	fmt.Println(types.TextAEqual("a", &t.Temporal))
	// Output:
	// 1 <nil>
	// 0 <nil>
}

func ExampleTextTConcat() {
	t, _ := types.TTextFromText(`["a"@2000-01-01, "b"@2000-01-02]`)
	r, _ := types.TextTConcat("x", &t.Temporal)
	fmt.Println(text(r.AsText(15)))
	// Output:
	// ["xa"@2000-01-01 00:00:00+00, "xb"@2000-01-02 00:00:00+00]
}

func ExampleTextContained() {
	s, _ := types.TextSetMake([]string{"a", "b"})
	fmt.Println(types.TextContained("a", s))
	fmt.Println(types.TextContained("c", s))
	// Output:
	// true <nil>
	// false <nil>
}
