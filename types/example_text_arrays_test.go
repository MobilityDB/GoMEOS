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

// An array of texts crosses as a []string, as a text the flat layer takes or
// answers alone is a string: #held_element of tools/objectgen.py reads each text
// MEOS answers with functions.TakeText, and each text a member hands MEOS is made
// by functions.MakeTexts and freed after the call. An array MEOS reads a NULL
// element of is a []*string, whose nil element is the NULL, as the pixels of
// SetValues are pointers. The values are those
// MobilityDB's SQL functions answer for the same arguments.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

// some points to a text, the element of an array whose nil elements are NULL, as
// #pixel of blocks_test.go points to a pixel.
func some(v string) *string { return &v }

func ExampleTText_Values() {
	t, _ := types.TTextFromText(`["a"@2000-01-01, "b"@2000-01-02, "a"@2000-01-03]`)
	fmt.Println(t.Values())
	// Output:
	// [a b] <nil>
}

func ExampleTextSetMake() {
	s, _ := types.TextSetMake([]string{"b", "a", "b"})
	fmt.Println(text(s.AsText(15)))
	// Output:
	// {"a", "b"}
}

func ExampleJsonb_ObjectKeys() {
	jb, _ := types.JsonbFromText(`{"a": 1, "b": "x"}`, false)
	fmt.Println(jb.ObjectKeys())
	// Output:
	// [a b] <nil>
}

func ExampleJsonbMakeTwoArg() {
	jb, err := types.JsonbMakeTwoArg([]string{"a", "b"}, []*string{some("1"), nil})
	fmt.Println(text(jb.AsText()), err)
	// Output:
	// {"a": "1", "b": null} <nil>
}

func ExampleJsonb_DeleteArray() {
	jb, _ := types.JsonbFromText(`{"a": 1, "b": "x", "c": 2}`, false)
	kept, err := jb.DeleteArray([]*string{some("a"), some("c")})
	fmt.Println(text(kept.AsText()), err)
	// Output:
	// {"b": "x"} <nil>
}

func ExampleJsonb_ExtractPathText() {
	jb, _ := types.JsonbFromText(`{"a": {"b": ["x", "y"]}}`, false)
	fmt.Println(jb.ExtractPathText([]*string{some("a"), some("b"), some("1")}))
	// Output:
	// y <nil>
}

// An array of C strings MEOS answers, one for each value of the slice it is given, is
// a []string, whose strings are those the writer of a single value answers.
func ExampleCBufferAsTextArray() {
	a, _ := types.CBufferFromText("Cbuffer(Point(1 1),0.5)")
	b, _ := types.CBufferFromText("Cbuffer(Point(2 2),1)")
	texts, err := types.CBufferAsTextArray([]*types.CBuffer{a, b}, 6)
	fmt.Println(len(texts), err)
	fmt.Println(texts[0] == text(a.AsText(6)), texts[1] == text(b.AsText(6)))
	fmt.Println(texts[0])
	// Output:
	// 2 <nil>
	// true true
	// Cbuffer(POINT(1 1),0.5)
}

func ExampleGeoAsEWKTArray() {
	a, _ := types.GeoFromText("SRID=5676;Point(1.123456 2)", -1)
	b, _ := types.GeoFromText("SRID=5676;Linestring(0 0,1 1)", -1)
	fmt.Println(types.GeoAsEWKTArray([]*types.Geo{a, b}, 3))
	// Output:
	// [SRID=5676;POINT(1.123 2) SRID=5676;LINESTRING(0 0,1 1)] <nil>
}
