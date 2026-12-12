package types_test

// The temporal Booleans: their readers, their value at a timestamp, the ever and
// always comparisons, which MEOS answers in three-valued logic (1 true, 0 false,
// -1 for an error), and the temporal Boolean operators. Each value is read from
// its text, as #ExampleTGeomPointFromText of example_types_io_test.go reads a
// temporal point, and a result the class Temporal holds is printed through
// AsText, as MEOS's temporal_out writes it.

import (
	"fmt"
	"time"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTBoolFromBaseTemp() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,TRUE@2022-10-03}")
	res, _ := types.TBoolFromBaseTemp(true, &seq.Temporal)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// {t@2022-10-01 00:00:00+00, t@2022-10-02 00:00:00+00, t@2022-10-03 00:00:00+00}
}

func ExampleTBoolSeqSetFromBaseTstzspanset() {
	ss, _ := types.TsTzSpanSetFromText("{[2023-01-01 08:00:00+00, 2023-01-02 08:00:00+00), (2023-01-03 10:00:00+00, 2023-01-04 12:00:00+00]}")
	res, _ := types.TBoolSeqSetFromBaseTstzspanset(true, &ss.SpanSet)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// {[t@2023-01-01 08:00:00+00, t@2023-01-02 08:00:00+00), (t@2023-01-03 10:00:00+00, t@2023-01-04 12:00:00+00]}
}

func ExampleTBool_String() {
	inst, _ := types.TBoolFromText("TRUE@2022-10-01")
	fmt.Println(inst)
	// Output:
	// t@2022-10-01 00:00:00+00
}

func ExampleTBool_ValueAtTimestamptz() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,TRUE@2022-10-03}")
	date, _ := time.Parse("2006-01-02", "2022-10-01")
	t, _ := functions.DatetimeToTimestamptz(date)
	fmt.Println(seq.ValueAtTimestamptz(t, true))
	// Output:
	// false true <nil>
}

func ExampleTBool_EEqual() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	res, ok, _ := seq.EEqual(true)
	fmt.Println(res == 1, ok)
	// Output:
	// false true
}

func ExampleTBool_TEqual() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	res, _ := seq.TEqual(false)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// {t@2022-10-01 00:00:00+00, t@2022-10-02 00:00:00+00, t@2022-10-03 00:00:00+00}
}

func ExampleTBool_TNotEqual() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02,FALSE@2022-10-03}")
	res, _ := seq.TNotEqual(false)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// {f@2022-10-01 00:00:00+00, f@2022-10-02 00:00:00+00, f@2022-10-03 00:00:00+00}
}

func ExampleTBool_TAnd() {
	seq, _ := types.TBoolFromText("{TRUE@2022-10-01, TRUE@2022-10-02,TRUE@2022-10-03}")
	res, _ := seq.TAnd(true)
	fmt.Println(text(res.AsText(15)))
	// Output:
	// {t@2022-10-01 00:00:00+00, t@2022-10-02 00:00:00+00, t@2022-10-03 00:00:00+00}
}

func ExampleTBool_TNot() {
	seq, _ := types.TBoolFromText("{TRUE@2022-10-01, TRUE@2022-10-02,TRUE@2022-10-03}")
	res, _ := seq.TNot()
	fmt.Println(text(res.AsText(15)))
	// Output:
	// {f@2022-10-01 00:00:00+00, f@2022-10-02 00:00:00+00, f@2022-10-03 00:00:00+00}
}

func ExampleTBool_WhenTrue() {
	seq, _ := types.TBoolFromText("{TRUE@2022-10-01, FALSE@2022-10-02,TRUE@2022-10-03}")
	res, _ := seq.WhenTrue()
	fmt.Println(res)
	// Output:
	// {[2022-10-01 00:00:00+00, 2022-10-01 00:00:00+00], [2022-10-03 00:00:00+00, 2022-10-03 00:00:00+00]}
}
