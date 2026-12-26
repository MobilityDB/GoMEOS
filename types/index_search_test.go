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

package types

import (
	"fmt"
	"testing"

	"github.com/MobilityDB/GoMEOS/functions"
)

// A search appends the ids it finds to the array it is given, which
// index_result_create makes for them.
func TestSearchFillsTheArrayItIsGiven(t *testing.T) {
	tree, err := RTreeCreateIntspan()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		s, err := IntSpanFromText(fmt.Sprintf("[%d, %d)", i, i+1))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tree.InsertSpan(&s.Span, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	query, err := IntSpanFromText("[0, 2)")
	if err != nil {
		t.Fatal(err)
	}
	result, err := functions.IndexResultCreate()
	if err != nil {
		t.Fatal(err)
	}
	found := MeosArrayFromPointer(result.Pointer())
	n, err := tree.SearchSpan("overlaps", &query.Span, found)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("the search finds %d spans, want 2", n)
	}
	sum := int64(0)
	for i := 0; i < n; i++ {
		ok, id, err := functions.IndexResultID(result, i)
		if err != nil || !ok {
			t.Fatalf("id %d is not answered (%v)", i, err)
		}
		sum += id
	}
	if sum != 1+2 {
		t.Fatalf("the ids add up to %d, want 3", sum)
	}
	if err := found.Destroy(); err != nil {
		t.Fatal(err)
	}
}
