package main

import (
	"encoding/base64"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

func sendChartFile(portPath string) {
	chartPath := "charts/test-0.1.0.tgz"

	// Read the chart file
	fileData, err := os.ReadFile(chartPath)
	if err != nil {
		log.Printf("Failed to read chart file %s: %v", chartPath, err)
		return
	}

	// Base64 encode the file data
	encodedData := base64.StdEncoding.EncodeToString(fileData)

	// Open the port for writing
	file, err := os.OpenFile(portPath, os.O_WRONLY, 0)
	if err != nil {
		log.Printf("Failed to open port %s for writing: %v", portPath, err)
		return
	}
	defer file.Close()

	// Send the base64 encoded data followed by EOF marker
	_, err = file.WriteString(encodedData + "\n<<<EOF>>>\n")
	if err != nil {
		log.Printf("Failed to write to port %s: %v", portPath, err)
		return
	}

	log.Printf("Sent chart file (%d bytes, %d bytes encoded) via %s\n",
		len(fileData), len(encodedData), portPath)
}

func main() {
	// Set up logging to file
	logFile, err := os.OpenFile("log.txt", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)

	// Create a pair of connected pseudoterminals using socat
	// This avoids the ioctl issues and is more portable
	log.Println("Creating virtual serial port pair...")

	// Use socat to create a PTY pair
	cmd := exec.Command("socat", "-d", "-d", "pty,raw,echo=0,link=/tmp/vserial1", "pty,raw,echo=0,link=/tmp/vserial2")

	// Capture stderr to get the PTY paths
	stderr, err := cmd.StderrPipe()
	if err != nil {
		log.Fatalf("Failed to get stderr pipe: %v", err)
	}

	// Start the command
	err = cmd.Start()
	if err != nil {
		log.Fatalf("Failed to start socat: %v\nMake sure socat is installed: sudo apt-get install socat", err)
	}

	// Give socat time to initialize
	time.Sleep(100 * time.Millisecond)

	// Read the PTY paths from stderr
	buf := make([]byte, 1024)
	n, err := stderr.Read(buf)
	if err != nil && err != io.EOF {
		log.Printf("Warning: Could not read socat output: %v", err)
	}

	output := string(buf[:n])
	lines := strings.Split(output, "\n")

	var ptyPaths []string
	for _, line := range lines {
		if strings.Contains(line, "/dev/pts/") {
			// Extract PTY path
			parts := strings.Fields(line)
			for _, part := range parts {
				if strings.HasPrefix(part, "/dev/pts/") {
					ptyPaths = append(ptyPaths, part)
				}
			}
		}
	}

	if len(ptyPaths) >= 2 {
		log.Printf("Virtual serial ports created:\n")
		log.Printf("  Port 1: %s (or /tmp/vserial1)\n", ptyPaths[0])
		log.Printf("  Port 2: %s (or /tmp/vserial2)\n", ptyPaths[1])
	} else {
		log.Printf("Virtual serial ports created:\n")
		log.Printf("  Port 1: /tmp/vserial1\n")
		log.Printf("  Port 2: /tmp/vserial2\n")
	}

	log.Println("Use either port to connect your helm client.")
	log.Println("Data sent to one port will be received on the other.")

	// Monitor for data on the virtual serial ports and respond with chart data
	go func() {
		for {
			// Try to read from vserial1
			if file, err := os.OpenFile("/tmp/vserial1", os.O_RDONLY, 0); err == nil {
				buf := make([]byte, 1024)
				file.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
				n, err := file.Read(buf)
				if err == nil && n > 0 {
					request := string(buf[:n])
					log.Printf("Received request on vserial1: %s", request)

					// If it's a chart request, send the chart file
					if strings.Contains(request, "helm-chart") || strings.Contains(request, "GET") {
						sendChartFile("/tmp/vserial1")
					}
				}
				file.Close()
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Wait for the socat process to finish or for interruption
	log.Println("Virtual serial server running. Press Ctrl+C to stop.")
	err = cmd.Wait()
	if err != nil {
		log.Printf("socat process ended: %v", err)
	}
}
