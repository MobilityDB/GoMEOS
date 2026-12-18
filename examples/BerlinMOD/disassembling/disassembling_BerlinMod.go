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

// MEOS example: meos/examples/05_berlinmod_disassemble.c, each trip read from its
// HexWKB as #ExampleTGeomPointFromHexEWKB of types/example_types_io_test.go reads one.

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

type TripRecord struct {
	TripID int
	VehID  int
	Day    time.Time
	Seq    int
	Trip   *types.TGeomPoint
}

func main() {
	// Arrays to compute the results
	var trips []TripRecord

	// Get start time
	startTime := time.Now()

	// Initialize MEOS
	functions.MeosInitialize()
	functions.MeosInitializeTimezone("UTC")

	// Open the input CSV file
	file, err := os.Open("data/berlinmod_trips.csv")
	if err != nil {
		log.Fatalf("Error opening input file: %v\n", err)
	}
	defer file.Close()

	reader := csv.NewReader(bufio.NewReader(file))
	reader.FieldsPerRecord = -1 // To handle varying number of fields

	// Read the first line (headers)
	_, err = reader.Read()
	if err != nil {
		log.Fatalf("Error reading header: %v\n", err)
	}

	i := 0
	for {
		record, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			log.Fatalf("Error reading record: %v\n", err)
		}

		// Extract values
		tripID, _ := strconv.Atoi(record[0])
		vehID, _ := strconv.Atoi(record[1])
		dateBuffer := record[2]
		seq, _ := strconv.Atoi(record[3])
		tripBuffer := record[4]

		// Transform the date string into a time.Time value
		day, err := time.Parse("2006-01-02", dateBuffer) // Example format: "YYYY-MM-DD"
		if err != nil {
			log.Fatalf("Error parsing date: %v\n", err)
		}

		// Transform the trip string into a Temporal value
		trip, _ := types.TGeomPointFromHexWKB(tripBuffer)

		// Save the trip record
		new_trip := TripRecord{
			TripID: tripID,
			VehID:  vehID,
			Day:    day,
			Seq:    seq,
			Trip:   trip,
		}
		trips = append(trips, new_trip)
		i++
	}

	recordsIn := i

	// Open the output CSV file
	outputFile, err := os.Create("data/berlinmod_instants.csv")
	if err != nil {
		log.Fatalf("Error creating output file: %v\n", err)
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	defer writer.Flush()

	// Write the header line
	writer.Write([]string{"tripid", "vehid", "day", "seqno", "geom", "t"})

	// The instants of all trips in timestamp order, the earlier trip first on a tie, as
	// the C program merges them: gathered trip by trip, then sorted stably
	type instantRow struct {
		t      int64
		record []string
	}
	var rows []instantRow
	for i := 0; i < len(trips); i++ {
		insts, _ := trips[i].Trip.Instants()
		for _, inst := range insts {
			dateStr := trips[i].Day.Format("2006-01-02")
			traj, _ := types.Cast[types.TGeomPoint](inst).Trajectory(false)
			geomStr, _ := traj.AsEWKT(6)
			t, _ := inst.StartTimestamptz()
			timeStr, _ := functions.TimestamptzOut(t)
			rows = append(rows, instantRow{t, []string{
				strconv.Itoa(trips[i].TripID),
				strconv.Itoa(trips[i].VehID),
				dateStr,
				strconv.Itoa(trips[i].Seq),
				geomStr,
				timeStr,
			}})
		}
	}
	sort.SliceStable(rows, func(a, b int) bool { return rows[a].t < rows[b].t })
	for _, row := range rows {
		writer.Write(row.record)
	}
	recordsOut := len(rows)
	fmt.Printf("%d trip records read from file 'berlinmod_trips.csv'.\n", recordsIn)
	fmt.Printf("%d observation records written in file 'berlinmod_instants.csv'.\n", recordsOut)

	// Calculate the elapsed time
	elapsedTime := time.Since(startTime)
	fmt.Printf("The program took %f seconds to execute\n", elapsedTime.Seconds())

	// Free memory (handled automatically in Go)
	// Finalize MEOS
	functions.MeosFinalize()
}
