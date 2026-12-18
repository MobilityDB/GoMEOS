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

// GoMEOS answers its own version under its own name (#GomeosVersion,
// #GomeosFullVersion) and that of the MEOS it links under MEOS's
// (#MeosVersion, #MeosFullVersion), never another binding's, read as
// #ExampleTemporalOut_size reads MeosVersion. In these tests GoMEOS is the
// module under development and reads (devel); a program that requires a tagged
// GoMEOS reads that tag. The full version is the version of
// GoMEOS followed by the full version of MEOS.

import (
	"fmt"
	"strings"

	"github.com/MobilityDB/GoMEOS/functions"
)

func ExampleGomeosVersion() {
	own := functions.GomeosVersion()
	fmt.Println(own)

	meos, err := functions.MeosVersion()
	fmt.Println(strings.HasPrefix(meos, "MEOS "), err)

	full, err := functions.GomeosFullVersion()
	meosFull, _ := functions.MeosFullVersion()
	fmt.Println(full == own+", "+meosFull, strings.HasPrefix(meosFull, "MEOS "), err)
	// Output:
	// GoMEOS (devel)
	// true <nil>
	// true true <nil>
}
