package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"syscall"
	"unsafe"
)

// ioctl constants for setting up PTYs
const (
	TIOCGPTN = 0x40045430 // Get PTY number
	TIOCSPTLCK = 0x40045431 // Lock/unlock PTY
)

func main() {
	// Open a master PTY
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		log.Fatalf("Failed to open /dev/ptmx: %v", err)
	}
	defer master.Close()

	// Get the PTY number
	var ptyNum int
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), uintptr(TIOCGPTN), uintptr(unsafe.Pointer(&ptyNum))); errno != 0 {
		log.Fatalf("Failed to get PTY number: %v", errno)
	}

	// Unlock the PTY
	var lock int = 0 // 0 for unlock
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), uintptr(TIOCSPTLCK), uintptr(unsafe.Pointer(&lock))); errno != 0 {
		log.Fatalf("Failed to unlock PTY: %v", errno)
	}

	// Construct the slave PTY path
	slavePath := fmt.Sprintf("/dev/pts/%d", ptyNum)
	fmt.Printf("Virtual serial port created: %s\n", slavePath)

	// In a real application, you would now use 'master' to read/write data
	// and connect another application to 'slavePath'.
	// For demonstration, we'll just read from the master and print.
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := master.Read(buf)
			if err != nil {
				if err != io.EOF {
					log.Printf("Error reading from master: %v", err)
				}
				return
			}
			fmt.Printf("Received from virtual port: %s\n", string(buf[:n]))
		}
	}()

	// Keep the program running to allow interaction with the virtual port
	select {}
}
