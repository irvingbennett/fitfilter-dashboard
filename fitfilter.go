package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tormoder/fit"
)

func main() {
	sourceDir := "." // Current directory
	targetDir := filepath.Join(sourceDir, "activities")

	// Create target directory if it doesn't exist
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		fmt.Printf("Error creating target directory: %v\n", err)
		return
	}

	files, err := os.ReadDir(sourceDir)
	if err != nil {
		fmt.Printf("Error reading source directory: %v\n", err)
		return
	}

	fmt.Println("Starting to process .fit files with Go...")
	moved, skipped, errors := 0, 0, 0

	for _, file := range files {
		// Only process files with .fit extension
		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".fit") {
			continue
		}

		filePath := filepath.Join(sourceDir, file.Name())

		// Process the file in an isolated function to guarantee file closure 
		// before we attempt to move it (avoids WinError 32)
		isActivity, err := checkIsActivity(filePath)
		if err != nil {
			fmt.Printf("Error processing %s: %v\n", file.Name(), err)
			errors++
			continue
		}

		if isActivity {
			destPath := filepath.Join(targetDir, file.Name())
			if err := os.Rename(filePath, destPath); err != nil {
				// If os.Rename fails because of cross-drive movement, fallback to copy/delete could be added,
				// but within the same directory it should work instantly.
				fmt.Printf("Error moving %s: %v\n", file.Name(), err)
				errors++
			} else {
				moved++
			}
		} else {
			skipped++
		}
	}

	fmt.Printf("\nProcessing complete!\n")
	fmt.Printf("Activities moved: %d\n", moved)
	fmt.Printf("Files skipped:    %d\n", skipped)
	fmt.Printf("Errors:           %d\n", errors)
}

// checkIsActivity opens, parses, and explicitly closes the file
func checkIsActivity(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close() // Guaranteed to close before the function returns

	// Parse the FIT file header and messages
	fitFile, err := fit.Decode(f)
	if err != nil {
		// If it's a completely empty file or completely corrupted header
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return false, nil
		}
		return false, err
	}

	// In the tormoder/fit library, if a FIT file represents an activity,
	// the parser populates the Activity field. Settings, courses, or monitoring
	// files will leave this nil or return a different type.
	_, err = fitFile.Activity()
	if err != nil {
		// If it's not an activity type, the SDK helper returns an error
		return false, nil
	}

	return true, nil
}