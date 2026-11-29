package types_test

import (
	"os"
	"testing"

	"github.com/MobilityDB/GoMEOS/functions"
)

// TestMain initializes MEOS, its time zone UTC, before the tests and examples of the package run,
// and finalizes it after them, as #TestMain of the root package's gomeos_main_test.go does, through
// the flat layer's functions.MeosInitialize, MeosInitializeTimezone and MeosFinalize.
func TestMain(m *testing.M) {
	if err := functions.MeosInitialize(); err != nil {
		panic(err)
	}
	if err := functions.MeosInitializeTimezone("UTC"); err != nil {
		panic(err)
	}
	// MEOS's default error handler ends the process, so an example that reads a
	// MEOS error back needs the handler that records the error and returns, as
	// #meosError of functions/cgo.go asks of every process.
	if err := functions.MeosInitializeNoexitErrorHandler(); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = functions.MeosFinalize()
	os.Exit(code)
}

// text is the string a writer of the package answers, or the error it answers in
// its place, so an example prints either in one call: fmt.Println(text(v.AsText(15))).
// The package's examples share no other helper; it stands beside #TestMain, which
// they share as well.
func text(s string, err error) string {
	if err != nil {
		return err.Error()
	}
	return s
}
