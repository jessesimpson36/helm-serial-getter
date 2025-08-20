package main

import (
	"fmt"
	"log"
	"time"

	"go.bug.st/serial"
)

func main() {
	// Replace with the actual path to your virtual serial port
	portName := "/dev/pts/X" // On Linux, replace X with the PTY number from the previous example
	// Or, on Windows, replace with "COMX" (e.g., "COM5")

	mode := &serial.Mode{
		BaudRate: 9600,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(portName, mode)
	if err != nil {
		log.Fatalf("Failed to open serial port: %v", err)
	}
	defer port.Close()

	fmt.Printf("Opened virtual serial port: %s\n", portName)

	// Write data to the virtual serial port
	_, err = port.Write([]byte("Hello from Go!\n"))
	if err != nil {
		log.Fatalf("Failed to write to serial port: %v", err)
	}
	fmt.Println("Data written to virtual port.")

	// Read data from the virtual serial port (optional)
	buf := make([]byte, 128)
	n, err := port.Read(buf)
	if err != nil && err != serial.ErrTimeout {
		log.Fatalf("Failed to read from serial port: %v", err)
	}
	if n > 0 {
		fmt.Printf("Read from virtual port: %s\n", string(buf[:n]))
	}

	time.Sleep(time.Second) // Allow time for interaction
}
