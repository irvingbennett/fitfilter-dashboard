package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tormoder/fit"
)

// GeoJSON structures
type FeatureCollection struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

type Feature struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties"`
	Geometry   Geometry               `json:"geometry"`
}

type Geometry struct {
	Type        string      `json:"type"`
	Coordinates [][]float64 `json:"coordinates"` // [longitude, latitude]
}

func main() {
	activitiesDir := "activities"
	outputFile := "map_data.json"

	files, err := os.ReadDir(activitiesDir)
	if err != nil {
		fmt.Printf("Error reading activities directory: %v\n", err)
		return
	}

	fmt.Printf("Found %d files in '%s' directory. Processing...\n", len(files), activitiesDir)

	var features []Feature
	successCount := 0
	errorCount := 0
	skippedCount := 0
	idCounter := 1

	for _, file := range files {
		// Process only .fit files
		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".fit") {
			continue
		}

		filePath := filepath.Join(activitiesDir, file.Name())

		feature, err := processFitFile(filePath, idCounter)
		if err != nil {
			fmt.Printf("Warning: failed to process %s: %v\n", file.Name(), err)
			errorCount++
			continue
		}

		if feature != nil {
			features = append(features, *feature)
			idCounter++
			successCount++
		} else {
			skippedCount++
		}
	}

	// Write the GeoJSON feature collection to file (minified for size)
	fc := FeatureCollection{
		Type:     "FeatureCollection",
		Features: features,
	}

	outData, err := json.Marshal(fc)
	if err != nil {
		fmt.Printf("Error marshaling GeoJSON: %v\n", err)
		return
	}

	err = os.WriteFile(outputFile, outData, 0644)
	if err != nil {
		fmt.Printf("Error writing to output file %s: %v\n", outputFile, err)
		return
	}

	// Also write map_data.js to allow local file loading (CORS bypass for double-clicking HTML)
	jsFile := "map_data.js"
	jsPrefix := []byte("const mapData = ")
	jsData := append(jsPrefix, outData...)
	jsData = append(jsData, ';')
	err = os.WriteFile(jsFile, jsData, 0644)
	if err != nil {
		fmt.Printf("Error writing to JS file %s: %v\n", jsFile, err)
		return
	}

	fmt.Printf("\nProcessing complete!\n")
	fmt.Printf("Successfully processed: %d files\n", successCount)
	fmt.Printf("Skipped (no GPS points): %d files\n", skippedCount)
	fmt.Printf("Errors:                  %d files\n", errorCount)
	fmt.Printf("Output written to:       %s and %s\n", outputFile, jsFile)
}

func processFitFile(path string, id int) (*Feature, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	fitFile, err := fit.Decode(f)
	if err != nil {
		return nil, err
	}

	activity, err := fitFile.Activity()
	if err != nil {
		// Not an activity FIT file, skip
		return nil, nil
	}

	if len(activity.Sessions) == 0 {
		return nil, fmt.Errorf("no session found in activity")
	}

	session := activity.Sessions[0]

	// Extract coordinates from records
	var coords [][]float64
	for _, r := range activity.Records {
		if r.PositionLat.Invalid() || r.PositionLong.Invalid() {
			continue
		}
		// GeoJSON coordinate order is [longitude, latitude]
		// Round to 5 decimal places (~1.1 meters accuracy) to reduce file size drastically
		lng := roundToFiveDecimals(r.PositionLong.Degrees())
		lat := roundToFiveDecimals(r.PositionLat.Degrees())
		coords = append(coords, []float64{lng, lat})
	}

	// If there are no valid GPS points, we can't plot it on the map
	if len(coords) == 0 {
		return nil, nil
	}

	// Distance is in centimeters in session, convert to meters
	distanceMeters := float64(session.TotalDistance) / 100.0
	distanceKm := distanceMeters / 1000.0

	// Simplify path based on distance to keep map_data.json size reasonable
	// Short tracks (< 5km) need fewer points, longer tracks need more
	maxPoints := 50
	if distanceKm >= 15.0 {
		maxPoints = 200
	} else if distanceKm >= 5.0 {
		maxPoints = 100
	}
	coords = downsampleCoords(coords, maxPoints)

	// Calculate and format duration
	// TotalTimerTime is in milliseconds in FIT, convert to seconds
	durationSec := float64(session.TotalTimerTime) / 1000.0
	if durationSec <= 0 {
		// Fallback to elapsed time if timer time is 0
		durationSec = float64(session.TotalElapsedTime) / 1000.0
	}
	durationStr := formatDuration(durationSec)

	// Format pace or speed
	avgPaceStr := formatPace(durationSec, distanceMeters)

	// Format elevation gain/loss
	// Ascent/Descent are in meters. In the FIT protocol, 65535 (0xFFFF) is the sentinel value for invalid/unset data.
	elevationGain := int(session.TotalAscent)
	if session.TotalAscent == 65535 {
		elevationGain = 0
	}
	elevationLoss := int(session.TotalDescent)
	if session.TotalDescent == 65535 {
		elevationLoss = 0
	}

	// If session data is invalid (65535), calculate it from trackpoints
	if session.TotalAscent == 65535 || session.TotalDescent == 65535 {
		var calculatedGain float64 = 0
		var calculatedLoss float64 = 0
		var lastElev float64 = -9999.0 // Sentinel for first valid point
		const noiseThreshold = 0.5     // Ignore changes smaller than 50cm to prevent noise inflation

		for _, r := range activity.Records {
			if r.PositionLat.Invalid() || r.PositionLong.Invalid() || r.Altitude == 65535 {
				continue
			}

			// Convert FIT altitude to meters using your existing formula
			currentElev := float64(r.Altitude)/5.0 - 500.0

			if lastElev != -9999.0 {
				diff := currentElev - lastElev
				if math.Abs(diff) >= noiseThreshold {
					if diff > 0 {
						calculatedGain += diff
					} else {
						calculatedLoss += math.Abs(diff)
					}
				}
			}
			lastElev = currentElev
		}

		// Only override if the original session metric was missing/invalid
		if session.TotalAscent == 65535 {
			elevationGain = int(math.Round(calculatedGain))
		}
		if session.TotalDescent == 65535 {
			elevationLoss = int(math.Round(calculatedLoss))
		}
	}

	sportStr := session.Sport.String()
	subSportStr := session.SubSport.String()

	// Formatting activity type name nicely
	activityType := sportStr
	if subSportStr != "Generic" && subSportStr != "Invalid" && subSportStr != "" {
		activityType = subSportStr + " " + sportStr
	}

	// Format a descriptive title
	startTimeStr := session.StartTime.Format("2006-01-02 15:04")
	title := fmt.Sprintf("%s - %s", activityType, startTimeStr)

	filename := filepath.Base(path)
	gpxFilename := strings.TrimSuffix(filename, ".fit") + ".gpx"
	gpxPath := filepath.Join("gpx_exports", gpxFilename)
	err = writeGPX(gpxPath, title, sportStr, activity.Records)
	if err != nil {
		return nil, fmt.Errorf("failed to write GPX: %v", err)
	}

	// Build the GeoJSON feature
	properties := map[string]interface{}{
		"id":               id,
		"filename":         filename,
		"gpx_filename":     gpxFilename,
		"title":            title,
		"sport":            sportStr,
		"sub_sport":        subSportStr,
		"activity_type":    activityType,
		"distance_km":      roundToTwoDecimals(distanceKm),
		"duration_seconds": durationSec,
		"duration_str":     durationStr,
		"elevation_gain":   elevationGain,
		"elevation_loss":   elevationLoss,
		"avg_pace":         avgPaceStr,
		"start_time":       session.StartTime.Format(time.RFC3339),
	}

	feature := &Feature{
		Type:       "Feature",
		Properties: properties,
		Geometry: Geometry{
			Type:        "LineString",
			Coordinates: coords,
		},
	}

	return feature, nil
}

// downsampleCoords takes a slice of coordinates and returns a downsampled version
// with at most maxPoints, keeping the first and last points.
func downsampleCoords(coords [][]float64, maxPoints int) [][]float64 {
	n := len(coords)
	if n <= maxPoints {
		return coords
	}

	step := float64(n-1) / float64(maxPoints-1)
	result := make([][]float64, maxPoints)
	result[0] = coords[0]
	for i := 1; i < maxPoints-1; i++ {
		index := int(math.Round(float64(i) * step))
		result[i] = coords[index]
	}
	result[maxPoints-1] = coords[n-1]
	return result
}

func formatDuration(sec float64) string {
	h := int(sec) / 3600
	m := (int(sec) % 3600) / 60
	s := int(sec) % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func formatPace(sec float64, distMeters float64) string {
	if distMeters <= 0 || sec <= 0 {
		return "-:--"
	}
	distKm := distMeters / 1000.0
	paceMinPerKm := (sec / 60.0) / distKm

	// Pace shouldn't be excessively slow or fast to avoid overflow or formatting weirdness
	if paceMinPerKm > 999 {
		return "--:--"
	}

	min := int(paceMinPerKm)
	secPart := int(math.Round((paceMinPerKm - float64(min)) * 60.0))
	if secPart >= 60 {
		min++
		secPart = 0
	}
	return fmt.Sprintf("%d:%02d/km", min, secPart)
}

func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}

func roundToFiveDecimals(val float64) float64 {
	return math.Round(val*100000) / 100000
}

func writeGPX(gpxPath string, title string, sport string, records []*fit.RecordMsg) error {
	dir := filepath.Dir(gpxPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.Create(gpxPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, _ = f.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="FitFilter" xmlns="http://www.topografix.com/GPX/1/1" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="http://www.topografix.com/GPX/1/1 http://www.topografix.com/GPX/1/1/gpx.xsd">
`)

	if len(records) > 0 {
		_, _ = fmt.Fprintf(f, "  <metadata>\n    <time>%s</time>\n  </metadata>\n", records[0].Timestamp.UTC().Format(time.RFC3339))
	}

	_, _ = fmt.Fprintf(f, "  <trk>\n    <name>%s</name>\n    <type>%s</type>\n    <trkseg>\n", title, strings.ToLower(sport))

	for _, r := range records {
		if r.PositionLat.Invalid() || r.PositionLong.Invalid() {
			continue
		}
		lat := r.PositionLat.Degrees()
		lon := r.PositionLong.Degrees()
		tStr := r.Timestamp.UTC().Format(time.RFC3339)

		if r.Altitude != 65535 {
			ele := float64(r.Altitude)/5.0 - 500.0
			_, _ = fmt.Fprintf(f, "      <trkpt lat=\"%.6f\" lon=\"%.6f\">\n        <ele>%.2f</ele>\n        <time>%s</time>\n      </trkpt>\n", lat, lon, ele, tStr)
		} else {
			_, _ = fmt.Fprintf(f, "      <trkpt lat=\"%.6f\" lon=\"%.6f\">\n        <time>%s</time>\n      </trkpt>\n", lat, lon, tStr)
		}
	}

	_, _ = f.WriteString("    </trkseg>\n  </trk>\n</gpx>\n")
	return nil
}
