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

package types_test

// SQL builds a temporal circular buffer from a temporal point and a temporal
// float, tcbuffer(tgeompoint, tfloat), and a temporal pose alike: neither
// argument is a value of the class built, so the constructor is a function of
// the package taking both (#built_of_another of tools/objectgen.py).

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTCBufferMake() {
	point, _ := types.TGeomPointFromText("[Point(0 0)@2026-01-01, Point(10 0)@2026-01-02]")
	radius, _ := types.TFloatFromText("[1@2026-01-01, 2@2026-01-02]")
	made, err := types.TCBufferMake(&point.Temporal, &radius.Temporal)
	fmt.Println(err)
	want, _ := types.TCBufferFromText("[Cbuffer(Point(0 0),1)@2026-01-01, Cbuffer(Point(10 0),2)@2026-01-02]")
	fmt.Println(made.Eq(&want.Temporal))
	// Output:
	// <nil>
	// true <nil>
}

func ExampleTPoseMake() {
	point, _ := types.TGeomPointFromText("[Point(0 0)@2026-01-01, Point(10 0)@2026-01-02]")
	angle, _ := types.TFloatFromText("[1@2026-01-01, 2@2026-01-02]")
	made, err := types.TPoseMake(&point.Temporal, &angle.Temporal)
	fmt.Println(err)
	want, _ := types.TPoseFromText("[Pose(Point(0 0),1)@2026-01-01, Pose(Point(10 0),2)@2026-01-02]")
	fmt.Println(made.Eq(&want.Temporal))
	// Output:
	// <nil>
	// true <nil>
}
