package types_test

// The object layer and the flat layer each declare their own view of the MEOS
// structs, and cgo types are package-scoped, so the opaque pointer is what both
// sides agree on, which is what these examples exercise: a value of a class
// reaches a flat wrapper through its pointer, the pointer survives the crossing
// unchanged, and an absent handle stays absent. Each value is read from its text,
// as #ExampleTGeomPointFromText of example_types_io_test.go reads a temporal point.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTemporalFromPointer() {
	tb, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02, TRUE@2022-10-03}")

	// Hand the value to the flat layer through its pointer, and let a flat wrapper
	// read it.
	crossed := functions.TemporalFromPointer(tb.Pointer())
	instants, err := functions.TemporalNumInstants(crossed)
	subtype, err2 := functions.TemporalSubtype(crossed)
	fmt.Println(instants, err, subtype, err2)
	// Output:
	// 3 <nil> Sequence <nil>
}

func Example_temporalPointer() {
	tb, _ := types.TBoolFromText("{FALSE@2022-10-01, TRUE@2022-10-03}")
	crossed := functions.TemporalFromPointer(tb.Pointer())

	// The pointer survives the round trip unchanged, so the boundary carries
	// the handle rather than copying what it points at.
	fmt.Println(crossed.Pointer() == tb.Pointer())
	// Output:
	// true
}

// A MEOS entry answering NULL crosses as a nil value of the class rather than a
// value wrapping nothing, as #ExampleTGeomPointFromText of example_types_io_test.go
// reads a value that is there, and the flat layer's nil handle answers a nil
// pointer.
func ExampleTemporalFromPointer_absent() {
	absent := types.TemporalFromPointer(nil)
	fmt.Println(absent == nil, functions.TemporalFromPointer(nil).Pointer() == nil)
	// Output:
	// true true
}
