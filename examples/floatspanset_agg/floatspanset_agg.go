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

	fmt.Println("Processing records (one marker per span set)")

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
