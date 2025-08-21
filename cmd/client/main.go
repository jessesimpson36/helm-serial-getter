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

	return "/"+ptyPath, chartName, nil
}

func main() {
	if len(os.Args) != 2 {
		// log all inputted args
		log.Printf("Inputted args: %v", os.Args)
		log.Printf("Inputted args length: %v", len(os.Args))
		log.Fatalf("Usage: %s serial://path/to/pty/chartName.tgz", os.Args[0])

	}

	serialURL := os.Args[1]
	ptyPath, chartName, err := parseSerialURL(serialURL)
	if err != nil {
		log.Fatalf("Error parsing serial URL: %v", err)
	}

	fmt.Printf("Parsed URL - PTY path: %s, Chart name: %s\n", ptyPath, chartName)

	mode := &serial.Mode{
		BaudRate: 9600,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	fmt.Printf("Attempting to connect to serial port: %s\n", ptyPath)

	// Retry connection a few times in case the server is still starting up
	var port serial.Port
	for i := 0; i < 5; i++ {
		port, err = serial.Open(ptyPath, mode)
		if err == nil {
			break
		}
		fmt.Printf("Connection attempt %d failed: %v\n", i+1, err)
		time.Sleep(time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to open serial port after 5 attempts: %v\nMake sure the server is running.", err)
	}
	defer port.Close()

	fmt.Printf("Successfully opened serial port: %s\n", ptyPath)

	// Send a helm chart request using the chart name from the URL
	chartRequest := fmt.Sprintf("GET helm-chart %s\n", chartName)
	_, err = port.Write([]byte(chartRequest))
	if err != nil {
		log.Fatalf("Failed to write to serial port: %v", err)
	}
	fmt.Printf("Sent chart request: %s", chartRequest)

	// Read response until EOF marker is found
	var receivedData strings.Builder
	buf := make([]byte, 1024)

	fmt.Println("Reading chart data...")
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
				fmt.Println("EOF marker detected, transfer complete!")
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
			// Save the decoded file using the chart name from the URL
			err = os.WriteFile(chartName, decodedData, 0644)
			if err != nil {
				log.Printf("Failed to save file: %v", err)
			} else {
				fmt.Printf("Successfully saved chart file as %s (%d bytes)\n", chartName, len(decodedData))
			}
		}
	} else {
		fmt.Printf("Received data without EOF marker: %s\n", fullData)
	}

	fmt.Println("Client finished.")
}
