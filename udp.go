package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: udp.go <target> <port> <duration_seconds>")
		return
	}

	target := os.Args[1]
	portStr := os.Args[2]
	durationStr := os.Args[3]

	port, err := strconv.Atoi(portStr)
	if err != nil {
		fmt.Println("Invalid port:", err)
		return
	}

	duration, err := strconv.Atoi(durationStr)
	if err != nil {
		fmt.Println("Invalid duration:", err)
		return
	}

	fmt.Printf("UDP Flooder (placeholder): Attacking %s:%d for %d seconds\n", target, port, duration)
	// In a real scenario, UDP flooding logic would be here.
	// For example, sending UDP packets to the target:port.
	
	// Simulate attack duration
	time.Sleep(time.Duration(duration) * time.Second)
	fmt.Printf("UDP Flooder: Attack on %s:%d finished.\n", target, port)
}
