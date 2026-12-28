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

// A pose chain MEOS writes through a parameter of its own, as the accessors by
// position and by time do, reaches the caller as the *PoseChain a function
// returning one answers, and an absent one as a nil value whose second result is
// false. The values are those of 551_posechainset.sql and 552_tposechain.sql.

import (
	"fmt"
	"time"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

func printChain(chain *types.PoseChain, ok bool, err error) {
	if chain == nil {
		fmt.Println(nil, ok, err)
		return
	}
	text, _ := chain.AsText(6)
	fmt.Println(text, ok, err)
}

func ExamplePoseChainSet_ValueN() {
	set, _ := types.PoseChainSetFromText(`{"PoseChain(Pose(Point(0 0), 0))", "PoseChain(Pose(Point(1 0), 0))"}`)
	printChain(set.ValueN(2))
	printChain(set.ValueN(99))
	// Output:
	// PoseChain(Pose(POINT(1 0),0)) true <nil>
	// <nil> false <nil>
}

func ExampleTPoseChain_ValueN() {
	seq, _ := types.TPoseChainFromText("{PoseChain(Pose(Point(0 0), 0))@2001-01-01, PoseChain(Pose(Point(1 1), 0))@2001-01-02}")
	printChain(seq.ValueN(2))
	printChain(seq.ValueN(3))
	// Output:
	// PoseChain(Pose(POINT(1 1),0)) true <nil>
	// <nil> false <nil>
}

func ExampleTPoseChain_ValueAtTimestamp() {
	seq, _ := types.TPoseChainFromText("{PoseChain(Pose(Point(0 0), 0))@2001-01-01, PoseChain(Pose(Point(1 1), 0))@2001-01-02}")
	date, _ := time.Parse("2006-01-02", "2001-01-02")
	t, _ := functions.DatetimeToTimestamptz(date)
	printChain(seq.ValueAtTimestamp(t, true))
	printChain(seq.ValueAtTimestamp(outside(), true))
	// Output:
	// PoseChain(Pose(POINT(1 1),0)) true <nil>
	// <nil> false <nil>
}
