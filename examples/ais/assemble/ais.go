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

// MEOS example: meos/examples/02_ais_read.c
// MEOS example: meos/examples/03_ais_assemble.c
// Each instant is read from its text as #ExampleTGeomPointFromText of
// types/example_types_io_test.go reads a temporal point.
import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/MobilityDB/GoMEOS/functions"
	"github.com/MobilityDB/GoMEOS/types"
)

// Define the AISRecord struct
type AISRecord struct {
	Timestamp time.Time
	MMSI      int64
	Latitude  float64
	Longitude float64
	SOG       float64
}

// Define the TripRecord struct
type TripRecord struct {
	MMSI int64
	// numinstants   int
	trip_instants []*types.Temporal
	SOG_instants  []*types.Temporal
	trip          *types.TGeogPoint
	SOG           *types.TFloat
}

const (
	MAX_TRIPS         = 5
	NO_INSTANTS_BATCH = 10000
)

func main() {
	// Get start time
	startTime := time.Now()
	functions.MeosInitialize()
	functions.MeosInitializeTimezone("UTC")
	// Open the CSV file

	file, err := os.Open("data/ais_instants.csv")
	if err != nil {
		log.Fatalf("Error opening input file: %v", err)
		functions.MeosFinalize()
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Read the header
	if _, err := reader.Read(); err != nil {
		log.Fatalf("Error reading header: %v", err)
	}

	// Initialize variables
	var trips [MAX_TRIPS]TripRecord
	numships := 0

	fmt.Printf("Reading the instants (one '*' marker every %d instants)\n", NO_INSTANTS_BATCH)

	// Process CSV records
	recordCount := 0
	nullCount := 0
	for {
		record, err := reader.Read()
		if err != nil {
			break
		}

		// Parse the record
		timestamp, err := time.Parse("2006-01-02 15:04:05", record[0])
		if err != nil {
			log.Printf("Error parsing timestamp: %v", err)
			nullCount++
			continue
		}

		mmsi, err := strconv.ParseInt(record[1], 10, 64)
		if err != nil {
			log.Printf("Error parsing MMSI: %v", err)
			nullCount++
			continue
		}

		latitude, err := strconv.ParseFloat(record[2], 64)
		if err != nil {
			log.Printf("Error parsing Latitude: %v", err)
			nullCount++
			continue
		}

		longitude, err := strconv.ParseFloat(record[3], 64)
		if err != nil {
			log.Printf("Error parsing Longitude: %v", err)
			nullCount++
			continue
		}

		sog, err := strconv.ParseFloat(record[4], 64)
		if err != nil {
			log.Printf("Error parsing SOG: %v", err)
			nullCount++
			continue
		}

		// Create an AISRecord instance
		rec := AISRecord{
			Timestamp: timestamp,
			MMSI:      mmsi,
			Latitude:  latitude,
			Longitude: longitude,
			SOG:       sog,
		}

		// Find the trip for the MMSI
		tripIndex := -1
		for i := 0; i < numships; i++ {
			if trips[i].MMSI == mmsi {
				tripIndex = i
				break
			}
		}

		// If no trip found, create a new one
		if tripIndex == -1 {
			if numships == MAX_TRIPS {
				log.Printf("The maximum number of ships in the input file is bigger than %d", MAX_TRIPS)
				break
			}
			tripIndex = numships
			trips[tripIndex].MMSI = mmsi
			numships++
		}

		// Add the record to the trip
		strPoint := fmt.Sprintf("SRID=4326;Point(%f %f)@%s+00", rec.Longitude, rec.Latitude, rec.Timestamp.Format("2006-01-02 15:04:05"))
		strFloat := fmt.Sprintf("%f@%s", rec.SOG, rec.Timestamp.Format("2006-01-02 15:04:05"))
		// fmt.Println(strPoint)
		// fmt.Println(strFloat)
		instPoint, _ := types.TGeogPointFromText(strPoint)
		instFloat, _ := types.TFloatFromText(strFloat)
		trips[tripIndex].trip_instants = append(trips[tripIndex].trip_instants, &instPoint.Temporal)
		trips[tripIndex].SOG_instants = append(trips[tripIndex].SOG_instants, &instFloat.Temporal)

		// Print marker for batches
		recordCount++
		if recordCount%NO_INSTANTS_BATCH == 0 {
			fmt.Print("*")
		}
	}

	fmt.Printf("\n%d records read.\n%d incomplete records ignored.\n", recordCount, nullCount)
	fmt.Printf("%d trips read.\n", numships)

	// Write the output to a new CSV file
	outputFile, err := os.Create("data/ais_trips_instants.csv")
	if err != nil {
		log.Fatalf("Error creating output file: %v", err)
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	defer writer.Flush()

	// Write the header
	writer.Write([]string{"mmsi", "trip_instants", "sog_instants"})

	// Write the trip data
	for i := 0; i < numships; i++ {
		trip := trips[i]
		for j, trip_instant := range trip.trip_instants {
			writer.Write([]string{
				strconv.FormatInt(trip.MMSI, 10),
				text(types.Cast[types.TGeogPoint](trip_instant).AsText(5)),
				text(trip.SOG_instants[j].AsText(5)),
			})
		}
	}
	for i := 0; i < numships; i++ {
		seq, _ := types.TSequenceMake(trips[i].trip_instants, true, true, "linear", true)
		trips[i].trip = types.Cast[types.TGeogPoint](seq)
		fmt.Printf("MMSI: %d, Number of input instants: %d\n", trips[i].MMSI, len(trips[i].SOG_instants))
		n, _ := trips[i].trip.NumInstants()
		d, _, _ := trips[i].trip.Length(true)
		fmt.Printf("  Trip -> Number of instants: %d, Distance travelled %f\n", n, d)
		sog, _ := types.TSequenceMake(trips[i].SOG_instants, true, true, "linear", true)
		trips[i].SOG = types.Cast[types.TFloat](sog)
		n, _ = trips[i].SOG.NumInstants()
		avg, _ := trips[i].SOG.TwAvg()
		fmt.Printf("  SOG -> Number of instants: %d, Time-weighted average %f\n", n, avg)
	}

	// Write the output to a new CSV file
	outputFile2, err2 := os.Create("data/ais_trips_seq.csv")
	if err2 != nil {
		log.Fatalf("Error creating output file: %v", err2)
	}
	defer outputFile2.Close()
	writer2 := csv.NewWriter(outputFile2)
	defer writer2.Flush()

	// Write the header
	writer2.Write([]string{"mmsi", "trip", "sog"})
	for i := 0; i < numships; i++ {
		writer2.Write([]string{
			strconv.FormatInt(trips[i].MMSI, 10),
			text(trips[i].trip.AsText(6)),
			text(trips[i].SOG.AsText(6)),
		})
	}
	// Calculate the elapsed time
	elapsedTime := time.Since(startTime)
	fmt.Printf("The program took %f seconds to execute\n", elapsedTime.Seconds())
}

// text is the string a writer answers, or "" when MEOS answers an error
func text(s string, err error) string {
	if err != nil {
		return ""
	}
	return s
}
