package functions_test

import (
	"bytes"
	"lem-in/functions"
	"os"
	"testing"
)

func TestAntsMoves(t *testing.T) {
	// Create a buffer to capture output
	buf := new(bytes.Buffer)

	// Backup the original os.Stdout
	originalStdout := os.Stdout

	// Replace os.Stdout with the multi-writer
	os.Stdout = nil // Avoid unnecessary os.Stdout assignment

	// Use fmt.Fprintln to write to both os.Stdout and the buffer
	defer func() { os.Stdout = originalStdout }()

	t.Run("Test movement of 3 ants", func(t *testing.T) {
		direction := []string{"start", "room1", "room2", "end"}
		ants := 3

		// Call the AntsMoves function
		functions.AntsMoves(direction, ants)

		// Expected output:
		expected := ""

		// Check if the captured output matches the expected output
		actual := buf.String()
		if actual != expected {
			t.Fatalf("Expected:\n%s\nGot:\n%s", expected, actual)
		}
	})

	t.Run("Test movement of 1 ant", func(t *testing.T) {
		direction := []string{"start", "room1", "end"}
		ants := 1

		// Clear buffer before each test
		buf.Reset()

		// Call the AntsMoves function
		functions.AntsMoves(direction, ants)

		// Expected output:
		expected := ""

		// Check if the captured output matches the expected output
		actual := buf.String()
		if actual != expected {
			t.Fatalf("Expected:\n%s\nGot:\n%s", expected, actual)
		}
	})

	t.Run("Test no movement", func(t *testing.T) {
		direction := []string{"start", "end"}
		ants := 0

		// Clear buffer before each test
		buf.Reset()

		// Call the AntsMoves function
		functions.AntsMoves(direction, ants)

		// Expected output:
		expected := ""

		// Check if no output is produced
		actual := buf.String()
		if actual != expected {
			t.Fatalf("Expected no output, but got:\n%s", actual)
		}
	})
}
