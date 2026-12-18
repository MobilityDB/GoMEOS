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

// A string MEOS answers comes with its size, written through a size_t *, so the
// generated wrapper takes no such argument and answers the string alone, as
// #ExampleTemporalAsMFJSON_nilSrs has it. The size counts bytes, so a value holding
// a character UTF-8 writes in two bytes reads back whole, and a function whose only
// parameter is that size takes no argument at all.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
)

func ExampleTemporalOut_size() {
	temp, err := functions.TtextIn(`{"Zürich"@2001-01-01, "Liège"@2001-01-02}`)
	if err != nil {
		fmt.Println(err)
		return
	}
	text, err := functions.TemporalOut(temp, 0)
	fmt.Println(text, err)

	version, err := functions.MeosVersion()
	fmt.Println(version != "", err)
	// Output:
	// {"Zürich"@2001-01-01 00:00:00+00, "Liège"@2001-01-02 00:00:00+00} <nil>
	// true <nil>
}
