package types_test

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

// The method of a readable name calls the function of the member it spells out:
// EverLessThan answers as ELessThan, AlwaysLessThan as ALessThan, as the example
// #ExampleTemporal_EEqual reads EEqual.
func ExampleTFloat_EverLessThan() {
	seq, _ := types.TFloatFromText("[1@2022-10-01, 3@2022-10-03]")
	short, _, _ := seq.ELessThan(2.0)
	ever, _, _ := seq.EverLessThan(2.0)
	always, _, _ := seq.AlwaysLessThan(2.0)
	fmt.Println(short == ever, ever, always)
	// Output:
	// true 1 0
}

// TemporalEqual answers as TEqual, as the example #ExampleTBool_TEqual_temporal reads it.
func ExampleTBool_TemporalEqual() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	res, _ := seq.TemporalEqual(&inst.Temporal)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// f@2022-10-01 00:00:00+00
}
