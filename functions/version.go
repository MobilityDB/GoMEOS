/*****************************************************************************
 *
 * This MobilityDB code is provided under The PostgreSQL License.
 * Copyright (c) 2020-2026, Université libre de Bruxelles and MobilityDB
 * contributors
 *
 * Permission to use, copy, modify, and distribute this software and its
 * documentation for any purpose, without fee, and without a written
 * agreement is hereby granted, provided that the above copyright notice and
 * this paragraph and the following two paragraphs appear in all copies.
 *
 * IN NO EVENT SHALL UNIVERSITE LIBRE DE BRUXELLES BE LIABLE TO ANY PARTY FOR
 * DIRECT, INDIRECT, SPECIAL, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, INCLUDING
 * LOST PROFITS, ARISING OUT OF THE USE OF THIS SOFTWARE AND ITS DOCUMENTATION,
 * EVEN IF UNIVERSITE LIBRE DE BRUXELLES HAS BEEN ADVISED OF THE POSSIBILITY
 * OF SUCH DAMAGE.
 *
 * UNIVERSITE LIBRE DE BRUXELLES SPECIFICALLY DISCLAIMS ANY WARRANTIES,
 * INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY
 * AND FITNESS FOR A PARTICULAR PURPOSE. THE SOFTWARE PROVIDED HEREUNDER IS ON
 * AN "AS IS" BASIS, AND UNIVERSITE LIBRE DE BRUXELLES HAS NO OBLIGATIONS TO
 * PROVIDE MAINTENANCE, SUPPORT, UPDATES, ENHANCEMENTS, OR MODIFICATIONS.
 *
 *****************************************************************************/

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
// its own tests and reads (devel) as well. tools/codegen.py writes this file,
// tools/templates/version.go.tmpl, into functions/version.go, its names and
// module path read from the binding's name and go.mod (#binding_version).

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
