package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.bug.st/serial"
)

func parseSerialURL(url string) (ptyPath string, chartName string, err error) {
	if !strings.HasPrefix(url, "serial://") {
		return "", "", fmt.Errorf("URL must start with serial://")
	}

	// Remove the serial:// prefix
	path := strings.TrimPrefix(url, "serial://")

	// Find the last / to separate the pty path from the chart filename
	lastSlash := strings.LastIndex(path, "/")
	if lastSlash == -1 {
		return "", "", fmt.Errorf("invalid URL format: expected serial://path/to/pty/chartName.tgz")
	}

	ptyPath = path[:lastSlash]
	chartName = path[lastSlash+1:]

	if ptyPath == "" || chartName == "" {
		return "", "", fmt.Errorf("invalid URL format: both pty path and chart name are required")
	}

	return "/" + ptyPath, chartName, nil
}

func main() {
	// Set up logging to file
	logFile, err := os.OpenFile("log.txt", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)

	if len(os.Args) < 2 {
		log.Fatalf("Usage: %s [options] serial://path/to/pty/chartName.tgz", os.Args[0])
	}

	// Get the URL from the last argument
	serialURL := os.Args[len(os.Args)-1]
	ptyPath, chartName, err := parseSerialURL(serialURL)
	if err != nil {
		log.Fatalf("Error parsing serial URL: %v", err)
	}

	log.Printf("Parsed URL - PTY path: %s, Chart name: %s\n", ptyPath, chartName)

	mode := &serial.Mode{
		BaudRate: 9600,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	log.Printf("Attempting to connect to serial port: %s\n", ptyPath)

	// Retry connection a few times in case the server is still starting up
	var port serial.Port
	for i := 0; i < 5; i++ {
		port, err = serial.Open(ptyPath, mode)
		if err == nil {
			break
		}
		log.Printf("Connection attempt %d failed: %v\n", i+1, err)
		time.Sleep(time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to open serial port after 5 attempts: %v\nMake sure the server is running.", err)
	}
	defer port.Close()

	log.Printf("Successfully opened serial port: %s\n", ptyPath)

	// Send a helm chart request using the chart name from the URL
	chartRequest := fmt.Sprintf("GET helm-chart %s\n", chartName)
	_, err = port.Write([]byte(chartRequest))
	if err != nil {
		log.Fatalf("Failed to write to serial port: %v", err)
	}
	log.Printf("Sent chart request: %s", chartRequest)

	// Read response until EOF marker is found
	var receivedData strings.Builder
	buf := make([]byte, 1024)

	log.Println("Reading chart data...")
	for {
		n, err := port.Read(buf)
		if err != nil {
			log.Printf("Error reading from serial port: %v", err)
			break
		}
		if n > 0 {
			data := string(buf[:n])
			receivedData.WriteString(data)

			// Check if we've received the EOF marker
			if strings.Contains(receivedData.String(), "<<<EOF>>>") {
				log.Println("EOF marker detected, transfer complete!")
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Extract the actual file data (everything before the EOF marker)
	fullData := receivedData.String()
	eofIndex := strings.Index(fullData, "<<<EOF>>>")
	if eofIndex != -1 {
		encodedData := strings.TrimSpace(fullData[:eofIndex])

		// Decode the base64 data
		decodedData, err := base64.StdEncoding.DecodeString(encodedData)
		if err != nil {
			log.Printf("Failed to decode base64 data: %v", err)
		} else {
			// Write the decoded file to stdout instead of saving to disk
			_, err = os.Stdout.Write(decodedData)
			if err != nil {
				log.Printf("Failed to write to stdout: %v", err)
			} else {
				log.Printf("Successfully wrote chart data to stdout (%d bytes)\n", len(decodedData))
			}
		}
	} else {
		log.Printf("Received data without EOF marker: %s\n", fullData)
	}

	log.Println("Client finished.")
}
