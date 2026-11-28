package functions

// The version of GoMEOS, under its own name, beside the version of the MEOS it
// links (#MeosVersion, #MeosFullVersion, generated from the catalog), as every
// binding of MEOS answers both: PyMEOS pymeos_version, JMEOS jmeos_version,
// MobilityDuck mobilityduckVersion. A Go module states its version in no source
// file: the go command records it in the build information of the program that
// depends on it, from the tag the program requires (v0.1.20 and so on). Built
// as the main module GoMEOS has no such tag and the build information reads
// (devel). A go test binary records no module at all, while every program that
// requires GoMEOS names it, so a build information naming no GoMEOS is that of
// its own tests and reads (devel) as well. tools/codegen.py copies this file,
// tools/templates/version.go.tmpl, verbatim into functions/version.go, as it
// copies tools/templates/casts.go.tmpl into functions/casts.go.

import "runtime/debug"

// The path of this module, as go.mod states it
const gomeosModule = "github.com/MobilityDB/GoMEOS"

// gomeosModuleVersion answers the version of GoMEOS the running program was
// built with, read from its build information
func gomeosModuleVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "(unknown)"
	}
	if info.Main.Path == gomeosModule {
		return info.Main.Version
	}
	for _, dep := range info.Deps {
		if dep.Path == gomeosModule {
			if dep.Replace != nil && dep.Replace.Version != "" {
				return dep.Replace.Version
			}
			return dep.Version
		}
	}
	return "(devel)"
}

// GomeosVersion answers the version of GoMEOS, "GoMEOS <module version>", as
// #MeosVersion answers that of MEOS
func GomeosVersion() string {
	return "GoMEOS " + gomeosModuleVersion()
}

// GomeosFullVersion answers the version of GoMEOS followed by the full version
// of the MEOS it links, as #MeosFullVersion states it
func GomeosFullVersion() (string, error) {
	meos, err := MeosFullVersion()
	if err != nil {
		return "", err
	}
	return GomeosVersion() + ", " + meos, nil
}
