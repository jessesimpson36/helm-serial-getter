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

func main() {
	// Use the virtual serial port created by serve.go
	portName := "/tmp/vserial2" // Connect to the second port
	// Alternative: you can also use the actual /dev/pts/X path shown by serve.go

	mode := &serial.Mode{
		BaudRate: 9600,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	fmt.Printf("Attempting to connect to virtual serial port: %s\n", portName)

	// Retry connection a few times in case the server is still starting up
	var port serial.Port
	var err error
	for i := 0; i < 5; i++ {
		port, err = serial.Open(portName, mode)
		if err == nil {
			break
		}
		fmt.Printf("Connection attempt %d failed: %v\n", i+1, err)
		time.Sleep(time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to open serial port after 5 attempts: %v\nMake sure serve.go is running first.", err)
	}
	defer port.Close()

	fmt.Printf("Successfully opened virtual serial port: %s\n", portName)

	// Simulate sending a helm chart request
	chartRequest := "GET helm-chart example/nginx-chart\n"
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
			// Save the decoded file
			outputFile := "received-chart.tgz"
			err = os.WriteFile(outputFile, decodedData, 0644)
			if err != nil {
				log.Printf("Failed to save file: %v", err)
			} else {
				fmt.Printf("Successfully saved chart file as %s (%d bytes)\n", outputFile, len(decodedData))
			}
		}
	} else {
		fmt.Printf("Received data without EOF marker: %s\n", fullData)
	}

	fmt.Println("Client finished.")
}
