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

// Every generated type reads and writes each format the catalog gives it under
// the portable name of the SQL function, <Class>From<Format> and As<Format>,
// and prints as its asText, a spatial value's points written as WKT. The
// examples reach the generated package as #ExampleTemporalFromPointer of
// example_pointer_boundary_test.go does, through the pointer both share.

import (
	"bytes"
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTGeomPointFromText() {
	temp, err := types.TGeomPointFromText("[Point(1 1)@2024-12-06, Point(2 2)@2024-12-07]")
	fmt.Println(temp, err)
	// Output:
	// [POINT(1 1)@2024-12-06 00:00:00+00, POINT(2 2)@2024-12-07 00:00:00+00] <nil>
}

func ExampleTGeomPointFromEWKT() {
	point, _ := types.TGeomPointFromEWKT("SRID=4326;Point(1 1)@2024-12-06")
	ewkt, err := point.AsEWKT(15)
	fmt.Println(ewkt, err)
	// Output:
	// SRID=4326;POINT(1 1)@2024-12-06 00:00:00+00 <nil>
}

func ExampleTGeomPointFromHexEWKB() {
	point, _ := types.TGeomPointFromEWKT("SRID=4326;Point(1 1)@2024-12-06")
	hex, _ := point.AsHexEWKB(0)
	read, err := types.TGeomPointFromHexEWKB(hex)
	fmt.Println(read, err)
	// Output:
	// POINT(1 1)@2024-12-06 00:00:00+00 <nil>
}

func Example_sequenceAtGeometry() {
	// A sequence carries the methods of its leaf, and a geometry argument is
	// a *Geo: TGeomPointSeq reaches TGeo.AtGeometry through TGeomPoint, whose
	// restriction MEOS answers as a sequence set. It reads the value as
	// #ExampleTGeomPointFromText does.
	temp, _ := types.TGeomPointFromText("[Point(0 0)@2024-12-06, Point(2 0)@2024-12-08]")
	seq := types.Cast[types.TGeomPointSeq](temp)
	box, _ := types.GeometryFromText("Polygon((0 -1,1 -1,1 1,0 1,0 -1))")
	at, err := seq.AtGeometry(&box.Geo)
	fmt.Println(types.Cast[types.TGeomPoint](at), err)
	// Output:
	// {[POINT(0 0)@2024-12-06 00:00:00+00, POINT(1 0)@2024-12-07 00:00:00+00]} <nil>
}

func Example_cbufferString() {
	cbuffer, _ := types.CBufferFromText("Cbuffer(Point(1 1),0.5)")
	fmt.Println(cbuffer)
	// Output:
	// Cbuffer(POINT(1 1),0.5)
}

func Example_floatSpanString() {
	span, _ := types.FloatSpanFromText("[8, 10]")
	fmt.Println(span)
	// Output:
	// [8, 10]
}

func Example_temporalEWKB() {
	point, _ := types.TGeomPointFromEWKT("SRID=4326;Point(1 1)@2024-12-06")
	wkb, err := point.AsEWKB(0)
	read, _ := types.TGeomPointFromEWKB(wkb)
	again, _ := read.AsEWKB(0)
	fmt.Println(len(wkb) > 0, err, bytes.Equal(wkb, again), read)
	// Output:
	// true <nil> true POINT(1 1)@2024-12-06 00:00:00+00
}

// A grid cell is a class held by value, and reads and writes its text, WKB and
// hex WKB as every type does, the expected text and hex WKB being what
// mobilitydb/test/quadbin/expected/350_quadbin.test.out and
// mobilitydb/test/s2cell/expected/600_s2cell.test.out hold, as
// #Example_temporalEWKB reads a value back from its own bytes.
func Example_quadbinFormats() {
	cell, err := types.QuadbinFromText("48427fffffffffff")
	text, _ := cell.AsText()
	hex, _ := cell.AsHexWKB(0)
	fromHex, _ := types.QuadbinFromHexWKB(hex)
	wkb, _ := cell.AsBinary(0)
	fromWKB, _ := types.QuadbinFromBinary(wkb)
	fmt.Println(cell, err, text, hex, fromHex == cell, fromWKB == cell)
	// Output:
	// 48427fffffffffff <nil> 48427fffffffffff 01470000FFFFFFFFFF7F4248 true true
}

func Example_s2cellFormats() {
	cell, err := types.S2CellFromText("47c3c444c")
	text, _ := cell.AsText()
	hex, _ := cell.AsHexWKB(0)
	fromHex, _ := types.S2CellFromHexWKB(hex)
	wkb, _ := cell.AsBinary(0)
	fromWKB, _ := types.S2CellFromBinary(wkb)
	fmt.Println(cell, err, text, hex, fromHex == cell, fromWKB == cell)
	// Output:
	// 47c3c444c <nil> 47c3c444c 01550000000000C044C4C347 true true
}

func Example_h3indexFormats() {
	cell, err := types.H3IndexFromText("8a2a1072b59ffff")
	text, _ := cell.AsText()
	hex, _ := cell.AsHexWKB(0)
	fromHex, _ := types.H3IndexFromHexWKB(hex)
	wkb, _ := cell.AsBinary(0)
	fromWKB, _ := types.H3IndexFromBinary(wkb)
	fmt.Println(cell, err, text, fromHex == cell, fromWKB == cell)
	// Output:
	// 8a2a1072b59ffff <nil> 8a2a1072b59ffff true true
}
