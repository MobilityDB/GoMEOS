package main

// MEOS example: meos/examples/01_hello_world.c, each temporal point read from its
// text as #ExampleTGeomPointFromText of types/example_types_io_test.go reads one.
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
	ss_linear_wkt := "{[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02],[POINT(3 3)@2000-01-03, POINT(3 3)@2000-01-04]}"
	ss_step_wkt := "Interp=Step;{[POINT(1 1)@2000-01-01, POINT(2 2)@2000-01-02],[POINT(3 3)@2000-01-03, POINT(3 3)@2000-01-04]}"

	/* Read WKT into temporal point object */
	inst, _ := types.TGeomPointFromText(inst_wkt)
	seq_disc, _ := types.TGeomPointFromText(seq_disc_wkt)
	seq_linear, _ := types.TGeomPointFromText(seq_linear_wkt)
	seq_step, _ := types.TGeomPointFromText(seq_step_wkt)
	ss_linear, _ := types.TGeomPointFromText(ss_linear_wkt)
	ss_step, _ := types.TGeomPointFromText(ss_step_wkt)

	out := func(p *types.TGeomPoint) string {
		s, _ := p.AsText(5)
		return s
	}
	fmt.Println("--------------------Temporal Instant--------------------")
	fmt.Println(out(inst))
	fmt.Println("--------------------Temporal Sequence with Discrete Interpolation--------------------")
	fmt.Println(out(seq_disc))
	fmt.Println("--------------------Temporal Sequence with Linear Interpolation--------------------")
	fmt.Println(out(seq_linear))
	fmt.Println("--------------------Temporal Sequence with Step Interpolation--------------------")
	fmt.Println(out(seq_step))
	fmt.Println("--------------------Temporal Sequence Set with Linear Interpolation--------------------")
	fmt.Println(out(ss_linear))
	fmt.Println("--------------------Temporal Sequence Set with Step Interpolation--------------------")
	fmt.Println(out(ss_step))
	functions.MeosFinalize()
}
