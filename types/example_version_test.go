package types_test

// GoMEOS answers its own version under its own name (#GomeosVersion,
// #GomeosFullVersion) and that of the MEOS it links under MEOS's
// (#MeosVersion, #MeosFullVersion), never another binding's, read as
// #ExampleTemporalOut_size reads MeosVersion. In these tests GoMEOS is the
// module under development and reads (devel); a program that requires a tagged
// GoMEOS reads that tag. The full version is the version of
// GoMEOS followed by the full version of MEOS.

import (
	"fmt"
	"strings"

	"github.com/MobilityDB/GoMEOS/functions"
)

func ExampleGomeosVersion() {
	own := functions.GomeosVersion()
	fmt.Println(own)

	meos, err := functions.MeosVersion()
	fmt.Println(strings.HasPrefix(meos, "MEOS "), err)

	full, err := functions.GomeosFullVersion()
	meosFull, _ := functions.MeosFullVersion()
	fmt.Println(full == own+", "+meosFull, strings.HasPrefix(meosFull, "MEOS "), err)
	// Output:
	// GoMEOS (devel)
	// true <nil>
	// true true <nil>
}
