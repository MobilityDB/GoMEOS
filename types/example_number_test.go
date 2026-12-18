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

// The number sets, spans and span sets: their readers and writers, conversions,
// accessors, transformations, and the set and position operators, each of which
// takes its second operand as `any` and calls the MEOS function of its type, as
// #Example_spanContainsByOperand of example_operators_test.go shows. A set value
// is numbered from 1, as MEOS's set_value_n numbers it.

import (
	"fmt"
	"math"

	"github.com/MobilityDB/GoMEOS/types"
)

func floatSet() *types.FloatSet {
	s, _ := types.FloatSetFromText("{1.23, 2.9, 3.6}")
	return s
}

func floatSet2() *types.FloatSet {
	s, _ := types.FloatSetFromText("{2.9, 4.70, 5.97, 1.23, 3.6}")
	return s
}

func ExampleFloatSetFromText() {
	fmt.Println(text(floatSet().AsText(5)))
	// Output:
	// {1.23, 2.9, 3.6}
}

func ExampleFloatSet_ToIntset() {
	res, _ := floatSet().ToIntset()
	fmt.Println(text(res.AsText(0)))
	// Output: {1, 2, 3}
}

func ExampleSet_ToSpanset() {
	res, _ := floatSet().ToSpanset()
	fmt.Println(text(res.AsText(5)))
	// Output: {[1.23, 1.23], [2.9, 2.9], [3.6, 3.6]}
}

func ExampleSet_NumValues() {
	fmt.Println(floatSet().NumValues())
	// Output: 3 <nil>
}

func ExampleFloatSet_Values() {
	fmt.Println(floatSet().Values())
	// Output: [1.23 2.9 3.6] <nil>
}

func ExampleFloatSet_StartValue() {
	fmt.Println(floatSet().StartValue())
	// Output: 1.23 <nil>
}

func ExampleFloatSet_EndValue() {
	fmt.Println(floatSet().EndValue())
	// Output: 3.6 <nil>
}

func ExampleFloatSet_ValueN() {
	s := floatSet()
	for n := 1; n <= 3; n++ {
		v, _, _ := s.ValueN(n)
		fmt.Println(v)
	}
	// Output:
	// 1.23
	// 2.9
	// 3.6
}

func ExampleFloatSet_Shift() {
	res, _ := floatSet().Shift(1.0)
	fmt.Println(text(res.AsText(5)))
	// Output: {2.23, 3.9, 4.6}
}

func ExampleFloatSet_Scale() {
	res, _ := floatSet().Scale(2.0)
	fmt.Println(text(res.AsText(5)))
	// Output: {1.23, 2.63928, 3.23}
}

func ExampleFloatSet_ShiftScale() {
	res, _ := floatSet().ShiftScale(1.0, 2.0)
	fmt.Println(text(res.AsText(5)))
	// Output: {2.23, 3.63928, 4.23}
}

func ExampleFloatSet_Contains() {
	fmt.Println(floatSet().Contains(2.0))
	fmt.Println(floatSet2().Contains(&floatSet().Set))
	// Output:
	// false <nil>
	// true <nil>
}

func ExampleFloatSet_Left() {
	fmt.Println(floatSet().Left(4.0))
	// Output: true <nil>
}

func ExampleFloatSet_Overleft() {
	fmt.Println(floatSet().Overleft(3.0))
	// Output: false <nil>
}

func ExampleFloatSet_Right() {
	fmt.Println(floatSet().Right(0.0))
	// Output: true <nil>
}

func ExampleFloatSet_Overright() {
	fmt.Println(floatSet().Overright(3.0))
	// Output: false <nil>
}

func ExampleFloatSet_Intersection() {
	res, _ := floatSet().Intersection(&floatSet2().Set)
	fmt.Println(text(types.Cast[types.Set](res).AsText(5)))
	// Output: {1.23, 2.9, 3.6}
}

func ExampleFloatSet_Minus() {
	res, _ := floatSet2().Minus(&floatSet().Set)
	fmt.Println(text(types.Cast[types.Set](res).AsText(5)))
	// Output: {4.7, 5.97}
}

func ExampleFloatSet_Minus_value() {
	res, _ := floatSet().Minus(2.0)
	fmt.Println(text(types.Cast[types.Set](res).AsText(5)))
	// Output: {1.23, 2.9, 3.6}
}

func ExampleFloatSet_Distance() {
	fmt.Println(floatSet().Distance(5.0))
	// Output: 1.4 <nil>
}

func ExampleFloatSet_Union() {
	res, _ := floatSet().Union(&floatSet2().Set)
	fmt.Println(text(types.Cast[types.Set](res).AsText(10)))
	// Output: {1.23, 2.9, 3.6, 4.7, 5.97}
}

func ExampleFloatSet_Union_value() {
	res, _ := floatSet().Union(4.0)
	fmt.Println(text(types.Cast[types.Set](res).AsText(10)))
	// Output: {1.23, 2.9, 3.6, 4}
}

func floatSpan() *types.FloatSpan {
	s, _ := types.FloatSpanFromText("[1.1, 3.3]")
	return s
}

func ExampleFloatSpanFromText() {
	fmt.Println(text(floatSpan().AsText(10)))
	// Output: [1.1, 3.3]
}

func ExampleFloatSpan_ToIntspan() {
	res, _ := floatSpan().ToIntspan()
	fmt.Println(text(res.AsText(0)))
	// Output: [1, 4)
}

func ExampleFloatSpan_Lower() {
	fmt.Println(floatSpan().Lower())
	// Output: 1.1 <nil>
}

func ExampleFloatSpan_Upper() {
	fmt.Println(floatSpan().Upper())
	// Output: 3.3 <nil>
}

func ExampleFloatSpan_Width() {
	fmt.Println(floatSpan().Width())
	// Output: 2.1999999999999997 <nil>
}

func ExampleFloatSpan_ShiftScale() {
	res, _ := floatSpan().ShiftScale(1.1, 2.2)
	fmt.Println(text(res.AsText(5)))
	// Output: [2.2, 4.4]
}

func ExampleFloatSpan_Scale() {
	res, _ := floatSpan().Scale(2.2)
	fmt.Println(text(res.AsText(5)))
	// Output: [1.1, 3.3]
}

func ExampleFloatSpan_Adjacent() {
	fmt.Println(floatSpan().Adjacent(3.4))
	// Output: false <nil>
}

func ExampleFloatSpan_Contains() {
	fmt.Println(floatSpan().Contains(2.2))
	// Output: true <nil>
}

func ExampleSpan_Same() {
	point, _ := types.FloatSpanFromText("[2.2, 2.2]")
	fmt.Println(floatSpan().Same(&point.Span))
	// Output: false <nil>
}

func ExampleFloatSpan_Left() {
	fmt.Println(floatSpan().Left(4.4))
	// Output: true <nil>
}

func ExampleFloatSpan_Overleft() {
	fmt.Println(floatSpan().Overleft(3.3))
	// Output: true <nil>
}

func ExampleFloatSpan_Right() {
	fmt.Println(floatSpan().Right(0.0))
	// Output: true <nil>
}

func ExampleFloatSpan_Overright() {
	fmt.Println(floatSpan().Overright(2.2))
	// Output: false <nil>
}

func ExampleFloatSpan_Distance() {
	other, _ := types.FloatSpanFromText("[2.2, 4.4]")
	fmt.Println(floatSpan().Distance(&other.Span))
	fmt.Println(floatSpan().Distance(20.0))
	// Output:
	// 0 <nil>
	// 16.7 <nil>
}

// The intersection of two spans is a span and that of a span and a span set a span
// set, so the operator answers a Collection, read back as the class MEOS answers,
// as #ExampleFloatSet_Intersection reads a set.
func ExampleFloatSpan_Intersection() {
	other, _ := types.FloatSpanFromText("[2.2, 4.4]")
	res, _ := floatSpan().Intersection(&other.Span)
	fmt.Println(text(types.Cast[types.Span](res).AsText(5)))
	// Output: [2.2, 3.3]
}

// The intersection of a set and a span is a span set, beside
// #ExampleFloatSet_Intersection over a set.
func ExampleFloatSet_Intersection_span() {
	res, _ := floatSet().Intersection(&floatSpan().Span)
	fmt.Println(text(types.Cast[types.SpanSet](res).AsText(5)))
	// Output: {[1.23, 1.23], [2.9, 2.9]}
}

func ExampleFloatSpan_Minus() {
	res, _ := floatSpan().Minus(2.2)
	fmt.Println(text(res.AsText(5)))
	// Output: {[1.1, 2.2), (2.2, 3.3]}
}

func ExampleFloatSpan_Union() {
	res, _ := floatSpan().Union(2.2)
	fmt.Println(text(res.AsText(5)))
	// Output: {[1.1, 3.3]}
}

func ExampleFloatSpanSetFromText() {
	ss, _ := types.FloatSpanSetFromText("{[1.1,3.3]}")
	fmt.Println(text(ss.AsText(10)))
	// Output: {[1.1, 3.3]}
}

func ExampleSpanSet_Span() {
	ss, _ := types.FloatSpanSetFromText("{[1.1,3.3]}")
	res, _ := ss.Span()
	fmt.Println(text(res.AsText(10)))
	// Output: [1.1, 3.3]
}

func floatSpanSet() *types.FloatSpanSet {
	ss, _ := types.FloatSpanSetFromText("{[1.1,4.4), [9.9,100.0]}")
	return ss
}

func ExampleFloatSpanSet_ToIntspanset() {
	res, _ := floatSpanSet().ToIntspanset()
	fmt.Println(text(res.AsText(0)))
	// Output: {[1, 4), [9, 101)}
}

func ExampleSpanSet_NumSpans() {
	fmt.Println(floatSpanSet().NumSpans())
	// Output: 2 <nil>
}

func ExampleFloatSpanSet_Width() {
	fmt.Println(floatSpanSet().Width(true))
	fmt.Println(floatSpanSet().Width(false))
	// Output:
	// 98.9 <nil>
	// 93.39999999999999 <nil>
}

func intSet() *types.IntSet {
	s, _ := types.IntSetFromText("{1, 2, 3}")
	return s
}

func intSet2() *types.IntSet {
	s, _ := types.IntSetFromText("{3, 4, 5}")
	return s
}

func ExampleIntSetFromText() {
	fmt.Println(text(intSet().AsText(0)))
	// Output:
	// {1, 2, 3}
}

func ExampleIntSet_ToFloatset() {
	res, _ := intSet().ToFloatset()
	fmt.Println(text(res.AsText(5)))
	// Output:
	// {1, 2, 3}
}

func ExampleIntSet_ToSpanset() {
	res, _ := intSet().ToSpanset()
	fmt.Println(text(res.AsText(0)))
	// Output:
	// {[1, 4)}
}

func ExampleIntSet_NumValues() {
	fmt.Println(intSet().NumValues())
	// Output:
	// 3 <nil>
}

func ExampleIntSet_Values() {
	fmt.Println(intSet().Values())
	// Output:
	// [1 2 3] <nil>
}

func ExampleIntSet_StartValue() {
	fmt.Println(intSet().StartValue())
	// Output:
	// 1 <nil>
}

func ExampleIntSet_EndValue() {
	fmt.Println(intSet().EndValue())
	// Output:
	// 3 <nil>
}

func ExampleIntSet_ValueN() {
	s := intSet()
	for n := 1; n <= 3; n++ {
		v, _, _ := s.ValueN(n)
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
	// 3
}

func ExampleIntSet_Shift() {
	res, _ := intSet().Shift(1)
	fmt.Println(text(res.AsText(0)))
	// Output:
	// {2, 3, 4}
}

func ExampleIntSet_Scale() {
	res, _ := intSet().Scale(2)
	fmt.Println(text(res.AsText(0)))
	// Output:
	// {1, 2, 4}
}

func ExampleIntSet_ShiftScale() {
	res, _ := intSet().ShiftScale(1, 2)
	fmt.Println(text(res.AsText(0)))
	// Output:
	// {2, 3, 5}
}

func ExampleIntSet_Contains() {
	fmt.Println(intSet().Contains(2))
	fmt.Println(intSet2().Contains(&intSet().Set))
	// Output:
	// true <nil>
	// false <nil>
}

// The operand of #ExampleIntSet_Contains given as an int out of the int32 range
// is refused with an error, never wrapped.
func ExampleIntSet_Contains_outOfRange() {
	fmt.Println(intSet().Contains(math.MaxInt32 + 1))
	// Output:
	// false Contains of IntSet takes an int32, not 2147483648
}

func ExampleIntSet_Left() {
	fmt.Println(intSet().Left(4))
	// Output:
	// true <nil>
}

func ExampleIntSet_Overleft() {
	fmt.Println(intSet().Overleft(3))
	// Output:
	// true <nil>
}

func ExampleIntSet_Right() {
	fmt.Println(intSet().Right(0))
	// Output:
	// true <nil>
}

func ExampleIntSet_Overright() {
	fmt.Println(intSet().Overright(3))
	// Output:
	// false <nil>
}

func ExampleIntSet_Intersection() {
	res, _ := intSet().Intersection(&intSet2().Set)
	fmt.Println(text(types.Cast[types.Set](res).AsText(0)))
	// Output:
	// {3}
}

func ExampleIntSet_Minus() {
	res, _ := intSet().Minus(&intSet2().Set)
	fmt.Println(text(types.Cast[types.Set](res).AsText(0)))
	// Output:
	// {1, 2}
}

func ExampleIntSet_Minus_value() {
	res, _ := intSet().Minus(2)
	fmt.Println(text(types.Cast[types.Set](res).AsText(0)))
	// Output:
	// {1, 3}
}

func ExampleIntSet_Distance() {
	fmt.Println(intSet().Distance(5))
	// Output:
	// 2 <nil>
}

func ExampleIntSet_Union() {
	res, _ := intSet().Union(&intSet2().Set)
	fmt.Println(text(types.Cast[types.Set](res).AsText(0)))
	// Output:
	// {1, 2, 3, 4, 5}
}

func ExampleIntSet_Union_value() {
	res, _ := intSet().Union(4)
	fmt.Println(text(types.Cast[types.Set](res).AsText(0)))
	// Output:
	// {1, 2, 3, 4}
}

func intSpan() *types.IntSpan {
	s, _ := types.IntSpanFromText("[4,5]")
	return s
}

func intSpan2() *types.IntSpan {
	s, _ := types.IntSpanFromText("[1,3]")
	return s
}

func ExampleIntSpanFromText() {
	fmt.Println(text(intSpan().AsText(0)))
	// Output:
	// [4, 6)
}

func ExampleSpan_ToSpanset() {
	res, _ := intSpan().ToSpanset()
	fmt.Println(text(res.AsText(0)))
	// Output:
	// {[4, 6)}
}

func ExampleIntSpan_ToFloatspan() {
	res, _ := intSpan().ToFloatspan()
	fmt.Println(text(res.AsText(10)))
	// Output:
	// [4, 5]
}

func ExampleIntSpan_Adjacent() {
	fmt.Println(intSpan().Adjacent(&intSpan2().Span))
	fmt.Println(intSpan().Adjacent(5))
	// Output:
	// true <nil>
	// false <nil>
}

func ExampleIntSpan_Contains() {
	fmt.Println(intSpan().Contains(&intSpan2().Span))
	fmt.Println(intSpan().Contains(200))
	// Output:
	// false <nil>
	// false <nil>
}

func ExampleIntSpan_Same() {
	point, _ := types.IntSpanFromText("[200, 200]")
	fmt.Println(intSpan().Same(&point.Span))
	fmt.Println(intSpan().Same(&intSpan().Span))
	// Output:
	// false <nil>
	// true <nil>
}

func ExampleIntSpan_Left() {
	fmt.Println(intSpan().Left(&intSpan2().Span))
	fmt.Println(intSpan().Left(6))
	// Output:
	// false <nil>
	// true <nil>
}

func ExampleIntSpan_Overleft() {
	fmt.Println(intSpan().Overleft(&intSpan2().Span))
	fmt.Println(intSpan().Overleft(4))
	// Output:
	// false <nil>
	// false <nil>
}

func ExampleIntSpan_Right() {
	fmt.Println(intSpan().Right(&intSpan2().Span))
	fmt.Println(intSpan().Right(6))
	// Output:
	// true <nil>
	// false <nil>
}

func ExampleIntSpan_Overright() {
	fmt.Println(intSpan().Overright(&intSpan2().Span))
	fmt.Println(intSpan().Overright(6))
	// Output:
	// true <nil>
	// false <nil>
}

func ExampleIntSpan_Union() {
	res, _ := intSpan().Union(&intSpan2().Span)
	fmt.Println(text(res.AsText(0)))
	// Output:
	// {[1, 6)}
}

func ExampleIntSpan_Minus() {
	res, _ := intSpan().Minus(&intSpan2().Span)
	fmt.Println(text(res.AsText(0)))
	// Output:
	// {[4, 6)}
}

func ExampleIntSpan_Distance() {
	fmt.Println(intSpan().Distance(200))
	// Output:
	// 195 <nil>
}

func ExampleIntSpan_Union_value() {
	res, _ := intSpan().Union(200)
	fmt.Println(text(res.AsText(0)))
	// Output:
	// {[4, 6), [200, 201)}
}
