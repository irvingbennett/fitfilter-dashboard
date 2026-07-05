package main

import (
	"fmt"
	"os"
	"path/filepath"

	connect "github.com/abrander/garmin-connect"
)

func main() {
	// email := os.Getenv("GARMIN_EMAIL")
	email := "irving@bennett.com.pa"
	// password := os.Getenv("GARMIN_PASSWORD")
	password := "4rJRx3GDJ4Tyj$8s"
	if email == "" || password == "" {
		fmt.Println("Error: Please set GARMIN_EMAIL and GARMIN_PASSWORD environment variables.")
		return
	}

	client := connect.NewClient(connect.Credentials(email, password))
	if err := client.Authenticate(); err != nil {
		fmt.Printf("Authentication failed: %v\n", err)
		return
	}
	fmt.Println("Successfully authenticated with Garmin Connect!")

	// Fetch recent activities
	activities, err := client.Activities("", 0, 20)
	if err != nil {
		fmt.Printf("Error fetching activity list: %v\n", err)
		return
	}

	downloadDir := "./incoming"
	_ = os.MkdirAll(downloadDir, 0755)

	for _, activity := range activities {
		// The structural ID field in abrander/garmin-connect is just .ID
		filename := fmt.Sprintf("%d.fit", activity.ID)

		if _, err := os.Stat(filepath.Join("activities", filename)); err == nil {
			continue
		}

		outPath := filepath.Join(downloadDir, filename)
		if _, err := os.Stat(outPath); err == nil {
			continue
		}

		f, err := os.Create(outPath)
		if err != nil {
			fmt.Printf("Error creating file %s: %v\n", filename, err)
			continue
		}

		// Use the predefined ActivityFormat constant for FIT
		err = client.ExportActivity(activity.ID, f, connect.ActivityFormatFIT)
		f.Close()

		if err != nil {
			fmt.Printf("Error downloading activity %d: %v\n", activity.ID, err)
			os.Remove(outPath)
		} else {
			fmt.Printf("Downloaded: %s\n", filename)
		}
	}
}
