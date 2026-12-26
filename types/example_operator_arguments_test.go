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

// An operator whose overloads take arguments after the operand they are chosen
// by takes those arguments as its own parameters and passes them to the
// overload chosen: TGeo's EDwithin(other, dist, spheroid) calls
// edwithin_tgeo_geo for a *Geo and edwithin_tgeo_tgeo for a *Temporal, and
// Nad(other, spheroid) nad_tgeo_geo, nad_tgeo_stbox or nad_tgeo_tgeo
// (#trailing of tools/objectgen.py). The values are those MobilityDB's SQL
// functions answer for the same arguments.

import (
	"fmt"

	"github.com/MobilityDB/GoMEOS/types"
)

func ExampleTGeo_EDwithin() {
	p, _ := types.TGeomPointFromText("[Point(0 0)@2000-01-01, Point(2 0)@2000-01-02]")
	q, _ := types.TGeomPointFromText("[Point(0 3)@2000-01-01, Point(2 3)@2000-01-02]")
	g, _ := types.GeometryFromText("Point(1 1)")
	fmt.Println(p.EDwithin(&g.Geo, 1.0, false))
	fmt.Println(p.EDwithin(&q.Temporal, 1.0, false))
	// Output:
	// 1 true <nil>
	// 0 true <nil>
}

func ExampleTGeo_Nad() {
	p, _ := types.TGeomPointFromText("[Point(0 0)@2000-01-01, Point(2 0)@2000-01-02]")
	q, _ := types.TGeomPointFromText("[Point(0 3)@2000-01-01, Point(2 3)@2000-01-02]")
	g, _ := types.GeometryFromText("Point(1 1)")
	fmt.Println(p.Nad(&g.Geo, false))
	fmt.Println(p.Nad(&q.Temporal, false))
	// Output:
	// 1 true <nil>
	// 3 true <nil>
}
