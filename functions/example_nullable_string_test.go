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

// A string argument MEOS accepts as NULL is a *string in the generated
// package, and nil passes NULL. The MF-JSON of a temporal point names no
// coordinate reference system for a nil srs and names the one given otherwise.
// The value reaches the generated package as #ExampleTemporalFromPointer has it.

import (
	"fmt"
	"strings"

	"github.com/MobilityDB/GoMEOS/functions"
)

func ExampleTemporalAsMFJSON_nilSrs() {
	temp, err := functions.TgeompointIn("[Point(1 1)@2001-01-01, Point(2 2)@2001-01-02]")
	if err != nil {
		fmt.Println(err)
		return
	}
	none, err := functions.TemporalAsMFJSON(temp, 0, 0, 6, nil)
	fmt.Println(strings.Contains(none, `"crs"`), err)

	srs := "EPSG:4326"
	named, err := functions.TemporalAsMFJSON(temp, 0, 0, 6, &srs)
	fmt.Println(strings.Contains(named, `"EPSG:4326"`), err)
	// Output:
	// false <nil>
	// true <nil>
}
