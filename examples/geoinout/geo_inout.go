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

package main

// Each geometry is written as WKT, GeoJSON and HexEWKB and read back, as
// #ExampleTGeomPointFromHexEWKB of types/example_types_io_test.go reads a temporal
// point back from its HexEWKB.
import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

// same says whether two geometries are the same, as MEOS's geo_same answers it.
func same(a, b *types.Geo) bool {
	res, err := a.Same(b)
	return err == nil && res
}

func main() {
	// Initialize MEOS
	functions.MeosInitialize()
	functions.MeosInitializeTimezone("UTC")

	// Input geometries in WKT format
	pointWKT := "POINT(1 1)"
	linestringWKT := "Linestring(1 1,2 2,1 1)"
	polygonWKT := "Polygon((1 1,1 2,2 2,2 1,1 1))"

	// Read WKT into geometries in SRID 4326, the one a GeoJSON geometry is in
	point, _ := types.GeoFromText(pointWKT, 4326)
	linestring, _ := types.GeoFromText(linestringWKT, 4326)
	polygon, _ := types.GeoFromText(polygonWKT, 4326)

	// Convert geometries to WKT
	pointText, _ := point.AsText(6)
	linestringText, _ := linestring.AsText(6)
	polygonText, _ := polygon.AsText(6)

	// Read the WKT strings back into geometries, in the SRID WKT does not state
	point1, _ := types.GeoFromText(pointText, 4326)
	linestring1, _ := types.GeoFromText(linestringText, 4326)
	polygon1, _ := types.GeoFromText(polygonText, 4326)

	// Each geometry read back is the same as the one written
	if !same(point, point1) {
		fmt.Printf("ERROR: Distinct input and output geometries in WKT\n%s\n%s\n", pointWKT, pointText)
	}
	if !same(linestring, linestring1) {
		fmt.Printf("ERROR: Distinct input and output geometries in WKT\n%s\n%s\n", linestringWKT, linestringText)
	}
	if !same(polygon, polygon1) {
		fmt.Printf("ERROR: Distinct input and output geometries in WKT\n%s\n%s\n", polygonWKT, polygonText)
	}

	// Convert geometries to GeoJSON
	pointGeoJSON, _ := point.AsGeoJSON(1, 6, nil)
	linestringGeoJSON, _ := linestring.AsGeoJSON(1, 6, nil)
	polygonGeoJSON, _ := polygon.AsGeoJSON(1, 6, nil)

	// Read the GeoJSON strings back into geometries
	point2, _ := types.GeoFromGeoJSON(pointGeoJSON)
	linestring2, _ := types.GeoFromGeoJSON(linestringGeoJSON)
	polygon2, _ := types.GeoFromGeoJSON(polygonGeoJSON)

	// Each geometry read back is the same as the one written
	if !same(point, point2) {
		fmt.Printf("ERROR: Distinct input and output geometries in GeoJSON\n%s\n%s\n", pointWKT, pointGeoJSON)
	}
	if !same(linestring, linestring2) {
		fmt.Printf("ERROR: Distinct input and output geometries in GeoJSON\n%s\n%s\n", linestringWKT, linestringGeoJSON)
	}
	if !same(polygon, polygon2) {
		fmt.Printf("ERROR: Distinct input and output geometries in GeoJSON\n%s\n%s\n", polygonWKT, polygonGeoJSON)
	}

	// Convert geometries to HexEWKB, the WKB variant read from the endian text as
	// the SQL asHexEWKB(geometry, 'XDR') reads it
	endian := "XDR"
	variant, _ := functions.WKBVariantFromEndian(&endian)
	pointHexEWKB, _ := point.AsHexEWKB(variant)
	linestringHexEWKB, _ := linestring.AsHexEWKB(variant)
	polygonHexEWKB, _ := polygon.AsHexEWKB(variant)

	// Read the HexEWKB strings back into geometries
	point3, _ := types.GeometryFromHexEWKB(pointHexEWKB)
	linestring3, _ := types.GeometryFromHexEWKB(linestringHexEWKB)
	polygon3, _ := types.GeometryFromHexEWKB(polygonHexEWKB)

	// Each geometry read back is the same as the one written
	if !same(point, point3) {
		fmt.Printf("ERROR: Distinct input and output geometries in HexEWKB\n%s\n%s\n", pointWKT, pointHexEWKB)
	}
	if !same(linestring, linestring3) {
		fmt.Printf("ERROR: Distinct input and output geometries in HexEWKB\n%s\n%s\n", linestringWKT, linestringHexEWKB)
	}
	if !same(polygon, polygon3) {
		fmt.Printf("ERROR: Distinct input and output geometries in HexEWKB\n%s\n%s\n", polygonWKT, polygonHexEWKB)
	}

	// Print results
	fmt.Printf("\n--------\n| Point |\n--------\n\nWKT:\n----\n%s\n\nText:\n-----\n%s\n\nGeoJSON:\n--------\n%s\nHexWKB:\n-------\n%s\n",
		pointWKT, pointText, pointGeoJSON, pointHexEWKB)
	fmt.Printf("\n-------------\n| Linestring |\n-------------\n\nWKT:\n----\n%s\n\nText:\n-----\n%s\n\nGeoJSON:\n--------\n%s\nHexWKB:\n-------\n%s\n",
		linestringWKT, linestringText, linestringGeoJSON, linestringHexEWKB)
	fmt.Printf("\n----------\n| Polygon |\n----------\n\nWKT:\n----\n%s\n\nText:\n-----\n%s\n\nGeoJSON:\n--------\n%s\nHexWKB:\n-------\n%s\n",
		polygonWKT, polygonText, polygonGeoJSON, polygonHexEWKB)

	// Finalize MEOS
	functions.MeosFinalize()
}
