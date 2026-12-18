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

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

// Constants
const (
	MaxLengthHeader  = 1024
	MaxLengthSpanSet = 1024
	NumberGroups     = 10
)

// Each group's span sets are unioned by types.SpanSetSpansetUnionAgg, the aggregate
// #Example_temporalAggregateOverloads of types/example_aggregate_overloads_test.go
// shows beside the others.
func main() {

	// Start timer
	startTime := time.Now()

	functions.MeosInitialize()
	functions.MeosInitializeTimezone("UTC")
	// The span sets of each group, aggregated once all are read
	var groups [NumberGroups][]*types.SpanSet
	// Open the CSV file
	file, err := os.Open("data/floatspanset.csv")
	if err != nil {
		fmt.Println("Error opening input file")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','

	// Read the header
	_, err = reader.Read()
	if err != nil {
		fmt.Println("Error reading header")
		return
	}

	noRecords := 0
	noNulls := 0

	for {
		record, err := reader.Read()
		if err != nil {
			break
		}

		// fmt.Println(len(record[0]))
		// fmt.Println(len(record[1]))
		if len(record) < 2 {
			fmt.Println("Record with missing values ignored")
			noNulls++
			continue
		}

		if len(record[1]) < 1 {
			fmt.Println("Record with missing values ignored")
			noNulls++
			continue
		}
		k, _ := strconv.Atoi(record[0])
		spansetBuffer := record[1]
		// fmt.Println(spansetBuffer)
		// Transform the string representing the span set into a SpanSet value
		ss, _ := types.FloatSpanSetFromText(spansetBuffer)
		// fmt.Println("read fss success!")
		// Union the span set into the appropriate group
		groupIndex := k % NumberGroups
		groups[groupIndex] = append(groups[groupIndex], &ss.SpanSet)
		// fmt.Println("update ss success!")
		// Output the span set value read
		spansetOut, _ := ss.AsText(3)
		fmt.Printf("k: %d, spanset: %s\n", k, spansetOut)

		noRecords++
	}

	fmt.Printf("\n%d records read.\n%d incomplete records ignored.\n", noRecords, noNulls)

	// Compute the final result
	for i := 0; i < NumberGroups; i++ {
		final, _ := types.SpanSetSpansetUnionAgg(groups[i])

		// Print the accumulated span set
		fmt.Printf("----------\n")
		fmt.Printf("Group: %d\n", i+1)
		fmt.Printf("----------\n")
		spansetOut, _ := final.AsText(3)
		fmt.Printf("spanset: %s\n", spansetOut)
	}

	// Calculate the elapsed time
	elapsedTime := time.Since(startTime)
	fmt.Printf("The program took %f seconds to execute\n", elapsedTime.Seconds())

	// Finalize MEOS
	functions.MeosFinalize()
}
