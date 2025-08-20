package main

import (
	"fmt"
	"log"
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

	// Read response (with timeout)
	buf := make([]byte, 1024)
	for i := 0; i < 10; i++ { // Try reading multiple times
		n, err := port.Read(buf)
		if err != nil {
			log.Printf("Error reading from serial port: %v", err)
			break
		}
		if n > 0 {
			fmt.Printf("Received response: %s", string(buf[:n]))
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("Client finished.")
}
