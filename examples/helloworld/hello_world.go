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

package main

// MEOS example: meos/examples/01_hello_world.c, each temporal point read from its
// text as #ExampleTGeomPointFromText of types/example_types_io_test.go reads one,
// and printed as its WKT and its MF-JSON.
import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func main() {
	functions.MeosInitialize()
	functions.MeosInitializeTimezone("UTC")

	/* Input temporal points in WKT format */
	inst_wkt := "POINT(1 1)@2000-01-01"
	seq_disc_wkt := "{POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02}"
	seq_linear_wkt := "[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02]"
	seq_step_wkt := "Interp=Step;[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02]"
	ss_linear_wkt := "{[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02]," +
		"[POINT(3 3)@2000-01-03, POINT(3 3)@2000-01-04]}"
	ss_step_wkt := "Interp=Step;{[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02]," +
		"[POINT(3 3)@2000-01-03, POINT(3 3)@2000-01-04]}"

	/* Read WKT into temporal point object */
	inst, _ := types.TGeomPointFromText(inst_wkt)
	seq_disc, _ := types.TGeomPointFromText(seq_disc_wkt)
	seq_linear, _ := types.TGeomPointFromText(seq_linear_wkt)
	seq_step, _ := types.TGeomPointFromText(seq_step_wkt)
	ss_linear, _ := types.TGeomPointFromText(ss_linear_wkt)
	ss_step, _ := types.TGeomPointFromText(ss_step_wkt)

	/* Convert result to MF-JSON */
	mfjson := func(p *types.TGeomPoint) string {
		s, _ := p.AsMFJSON(1, 3, 6, nil)
		return s
	}
	fmt.Printf("\n"+
		"--------------------\n"+
		"| Temporal Instant |\n"+
		"--------------------\n\n"+
		"WKT:\n"+
		"----\n%s\n\n"+
		"MF-JSON:\n"+
		"--------\n%s\n", inst_wkt, mfjson(inst))
	fmt.Printf("\n"+
		"-------------------------------------------------\n"+
		"| Temporal Sequence with Discrete Interpolation |\n"+
		"-------------------------------------------------\n"+
		"WKT:\n"+
		"----\n%s\n\n"+
		"MF-JSON:\n"+
		"--------\n%s\n", seq_disc_wkt, mfjson(seq_disc))
	fmt.Printf("\n"+
		"-----------------------------------------------\n"+
		"| Temporal Sequence with Linear Interpolation |\n"+
		"-----------------------------------------------\n"+
		"WKT:\n"+
		"----\n%s\n\n"+
		"MF-JSON:\n"+
		"--------\n%s\n", seq_linear_wkt, mfjson(seq_linear))
	fmt.Printf("\n"+
		"--------------------------------------------\n"+
		"| Temporal Sequence with Step Interpolation |\n"+
		"--------------------------------------------\n"+
		"WKT:\n"+
		"----\n%s\n\n"+
		"MF-JSON:\n"+
		"--------\n%s\n", seq_step_wkt, mfjson(seq_step))
	fmt.Printf("\n"+
		"---------------------------------------------------\n"+
		"| Temporal Sequence Set with Linear Interpolation |\n"+
		"---------------------------------------------------\n"+
		"WKT:\n"+
		"----\n%s\n\n"+
		"MF-JSON:\n"+
		"--------\n%s\n", ss_linear_wkt, mfjson(ss_linear))
	fmt.Printf("\n"+
		"------------------------------------------------\n"+
		"| Temporal Sequence Set with Step Interpolation |\n"+
		"------------------------------------------------\n"+
		"WKT:\n"+
		"----\n%s\n\n"+
		"MF-JSON:\n"+
		"--------\n%s\n", ss_step_wkt, mfjson(ss_step))

	functions.MeosFinalize()
}
