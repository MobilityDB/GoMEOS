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

// MEOS keeps the error of a call per operating-system thread, and Go may move a
// goroutine to another thread between two cgo calls, so a wrapper holds its
// thread from the call to the read of its error, as #beginCall of cgo.go states.

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/MobilityDB/GoMEOS/functions"
)

// TestErrorReachesItsCall counts, over goroutines that call MEOS at once, the
// valid calls that answer an error and the invalid calls that answer none.
func TestErrorReachesItsCall(t *testing.T) {
	const goroutines, calls = 32, 20000
	var validFailed, invalidSilent atomic.Int64
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(valid bool) {
			defer wg.Done()
			for i := 0; i < calls; i++ {
				if valid {
					if _, err := functions.FloatspanIn("[1, 2]"); err != nil {
						validFailed.Add(1)
					}
				} else if _, err := functions.FloatspanIn("nonsense"); err == nil {
					invalidSilent.Add(1)
				}
			}
		}(g%2 == 0)
	}
	wg.Wait()
	if v, s := validFailed.Load(), invalidSilent.Load(); v != 0 || s != 0 {
		t.Errorf("%d valid calls answer an error and %d invalid calls answer none, of %d each",
			v, s, goroutines/2*calls)
	}
}
