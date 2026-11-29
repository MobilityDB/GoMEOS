package types_test

// The operations every temporal value has: the ever comparison, which MEOS answers
// in three-valued logic, the temporal comparisons, and the WKB codecs. Each value
// is read from its text, as #ExampleTGeomPointFromText of example_types_io_test.go
// reads a temporal point.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTemporal_EverEq() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	res, _ := seq.Temporal.EverEq(&inst.Temporal)
	fmt.Println(res == 1)
	// Output:
	// false
}

func ExampleTBool_Teq_temporal() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	res, _ := seq.Teq(&inst.Temporal)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// f@2022-10-01 00:00:00+00
}

func ExampleTBool_Tne_temporal() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	res, _ := seq.Tne(&inst.Temporal)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// t@2022-10-01 00:00:00+00
}

func ExampleTemporal_AsWKB() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	wkb, _ := seq.AsWKB(4)
	res, _ := types.TemporalFromWKB(wkb)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// {f@2022-10-01 00:00:00+00, f@2022-10-02 00:00:00+00, f@2022-10-03 00:00:00+00}
}

func ExampleTemporal_AsHexWKB() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	fmt.Println(text(seq.AsHexWKB(4)))
	// Output:
	// 011A000603000000030000E06E8FEC8C020000004046AD008D02000000A01DCB148D0200
}

// An interpolation is taken as SQL writes it, read by MEOS interptype_from_string.
func ExampleTemporal_SetInterp() {
	seq, _ := types.TFloatFromText("Interp=Step;[1@2022-10-01, 2@2022-10-02]")
	lin, _ := seq.SetInterp("linear")
	interp, _ := lin.Interp()
	fmt.Println(interp)
	// Output:
	// Linear
}

func ExampleTemporal_SetInterp_step() {
	seq, _ := types.TFloatFromText("[1@2022-10-01, 1@2022-10-02]")
	step, _ := seq.SetInterp("step")
	interp, _ := step.Interp()
	fmt.Println(interp)
	// Output:
	// Step
}

// A text MEOS does not name is an error, as MEOS reports it.
func ExampleTemporal_SetInterp_unknown() {
	seq, _ := types.TFloatFromText("[1@2022-10-01, 2@2022-10-02]")
	_, err := seq.SetInterp("curved")
	fmt.Println(err != nil)
	// Output:
	// true
}
