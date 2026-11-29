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
	code := m.Run()
	_ = functions.MeosFinalize()
	os.Exit(code)
}
