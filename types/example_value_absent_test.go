package types_test

// A temporal value holds nothing outside its own span, and MEOS says so by
// answering NULL. These examples pin what the methods do with that answer: an
// accessor reports absence through a second result and leaves the error free for
// a MEOS failure, and a restriction answers a nil value the caller can test rather
// than something to dereference. Each value is read from its text, as
// #ExampleTGeomPointFromText of example_types_io_test.go reads a temporal point.

import (
	"fmt"
	"time"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func outside() int64 {
	date, _ := time.Parse("2006-01-02", "2021-01-01")
	t, _ := functions.DatetimeToTimestamptz(date)
	return t
}

func ExampleTBool_ValueAtTimestamptz_absent() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, FALSE@2022-10-02, TRUE@2022-10-03}")
	fmt.Println(seq.ValueAtTimestamptz(outside(), true))
	// Output:
	// false false <nil>
}

func ExampleTFloat_ValueAtTimestamptz_absent() {
	seq, _ := types.TFloatFromText("{1.2@2022-10-01, 2.3@2022-10-02, 3.4@2022-10-03}")
	fmt.Println(seq.ValueAtTimestamptz(outside(), true))
	// Output:
	// 0 false <nil>
}

func ExampleTemporal_AtTimestamptz_absent() {
	seq, _ := types.TBoolFromText("{FALSE@2022-10-01, TRUE@2022-10-03}")
	// Restricting to a moment the value does not cover leaves nothing, which
	// reaches Go as a nil Temporal rather than a handle onto nothing.
	res, err := seq.AtTimestamptz(outside())
	fmt.Println(res == nil, err)
	// Output:
	// true <nil>
}
