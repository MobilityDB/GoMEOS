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
	"os"
	"testing"

	"github.com/MobilityDB/GoMEOS/functions"
)

// TestMain initializes MEOS, its time zone UTC, before the tests and examples of the package run,
// and finalizes it after them, as #TestMain of the root package's gomeos_main_test.go does, through
// the flat layer's functions.MeosInitialize, MeosInitializeTimezone and MeosFinalize.
func TestMain(m *testing.M) {
	if err := functions.MeosInitialize(); err != nil {
		panic(err)
	}
	utc := "UTC"
	if err := functions.MeosInitializeTimezone(&utc); err != nil {
		panic(err)
	}
	// MEOS's default error handler ends the process, so an example that reads a
	// MEOS error back needs the handler that records the error and returns, as
	// #meosError of functions/cgo.go asks of every process.
	if err := functions.MeosInitializeNoexitErrorHandler(); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = functions.MeosFinalize()
	os.Exit(code)
}

// text is the string a writer of the package answers, or the error it answers in
// its place, so an example prints either in one call: fmt.Println(text(v.AsText(15))).
// The package's examples share no other helper; it stands beside #TestMain, which
// they share as well.
func text(s string, err error) string {
	if err != nil {
		return err.Error()
	}
	return s
}
