package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	// json.Unmarshal takes JSON text and fills in a Go variable for you.

	// Step 1: you have json text
	jsonLine := `{"status": "downloading", "downloaded_bytes": 5000}`
	// It's just a string. Go doesn't know what's inside it yet.

	// Step 2: You make a "box" to hold the data
	// Go is strict about types, so you must describe the shape of the data first. That's the struct:
	type DownloadProgress struct {
		Status          string `json:"Status"`
		DownloadedBytes int64  `json:"downloaded_bytes"`
	}
	// `json:"Status"` and `json:"downloaded_bytes"` are not value
	// they are labels to tell Unmarshal what key does the json line uses for a specific field
	// the json part: `json:""` is used to tell go: you will use this label when using the json package

	// Step 3: now we can use json.Unmarshal to convert jsonLine to an object of DownloadProgress struct
	var obj DownloadProgress

	if err := json.Unmarshal([]byte(jsonLine), &obj); err != nil {
		fmt.Println("JSON Conversion failed:", err)
	} else {
		fmt.Println("Object:", obj)
	}
}
