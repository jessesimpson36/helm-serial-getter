#!/bin/bash

# Test script for the serial chart server

echo "Starting serve process in background..."
./serve &
SERVE_PID=$!

# Give the serve process time to start
sleep 2

echo "Sending chart request..."
echo "GET helm-chart test" > /tmp/vserial1

# Give time for processing
sleep 1

echo "Reading response from serial port..."
timeout 2s cat /tmp/vserial1

# Clean up
kill $SERVE_PID
echo "Test completed."
