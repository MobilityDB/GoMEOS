package types_test

// The temporal points and the geometries: the trajectory of a temporal point
// written as GeoJSON, its values, its boxes, and a geometry's writers. Each value
// is read from its text, as #ExampleTGeomPointFromText of example_types_io_test.go
// reads one.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

const tpointSeq = "{POINT(1 1)@2022-10-01 00:00:00+00, POINT(2 2)@2022-10-02 00:00:00+00}"

func ExampleTPoint_Trajectory() {
	seq, _ := types.TGeomPointFromText(tpointSeq)
	traj, _ := seq.Trajectory(false)
	srs := "EPSG:4326"
	fmt.Println(text(traj.AsGeoJSON(1, 15, &srs)))
	// Output:
	// {"type":"MultiPoint","crs":{"type":"name","properties":{"name":"EPSG:4326"}},"bbox":[1.000000000000000,1.000000000000000,2.000000000000000,2.000000000000000],"coordinates":[[1,1],[2,2]]}
}

func ExampleTGeo_Values() {
	seq, _ := types.TGeomPointFromText(tpointSeq)
	geoms, _ := seq.Values()
	for _, g := range geoms {
		fmt.Println(text(g.AsText(10)))
	}
	// Output:
	// POINT(1 1)
	// POINT(2 2)
}

func ExampleTGeo_Stboxes() {
	seq, _ := types.TGeomPointFromText(tpointSeq)
	boxes, _ := seq.Stboxes()
	for _, box := range boxes {
		fmt.Println(text(box.AsText(10)))
	}
	// Output:
	// STBOX XT(((1,1),(1,1)),[2022-10-01 00:00:00+00, 2022-10-01 00:00:00+00])
	// STBOX XT(((2,2),(2,2)),[2022-10-02 00:00:00+00, 2022-10-02 00:00:00+00])
}

func ExampleTSpatial_ToStbox() {
	seq, _ := types.TGeomPointFromText(tpointSeq)
	box, _ := seq.ToStbox()
	fmt.Println(text(box.AsText(10)))
	// Output:
	// STBOX XT(((1,1),(2,2)),[2022-10-01 00:00:00+00, 2022-10-02 00:00:00+00])
}

func polygon() *types.Geo {
	g, _ := types.GeoFromText("POLYGON((1 1,1 2,2 2,2 1,1 1))", -1)
	return g
}

func ExampleGeo_AsText() {
	fmt.Println(text(polygon().AsText(5)))
	// Output:
	// POLYGON((1 1,1 2,2 2,2 1,1 1))
}

func ExampleGeo_AsGeoJSON() {
	srs := "EPSG:4326"
	fmt.Println(text(polygon().AsGeoJSON(1, 6, &srs)))
	// Output:
	// {"type":"Polygon","crs":{"type":"name","properties":{"name":"EPSG:4326"}},"bbox":[1.000000,1.000000,2.000000,2.000000],"coordinates":[[[1,1],[1,2],[2,2],[2,1],[1,1]]]}
}

// The writer takes the WKB variant, as #ExampleTemporal_AsHexWKB passes it, read
// from the endian text as the SQL asHexEWKB(geometry, 'XDR') reads it, through
// wkb_variant_from_endian.
func ExampleGeo_AsHexEWKB() {
	endian := "XDR"
	variant, _ := functions.WKBVariantFromEndian(&endian)
	fmt.Println(text(polygon().AsHexEWKB(variant)))
	// Output:
	// 000000000300000001000000053FF00000000000003FF00000000000003FF000000000000040000000000000004000000000000000400000000000000040000000000000003FF00000000000003FF00000000000003FF0000000000000
}

func ExampleGeo_AsEWKT() {
	fmt.Println(text(polygon().AsEWKT(5)))
	// Output:
	// POLYGON((1 1,1 2,2 2,2 1,1 1))
}
