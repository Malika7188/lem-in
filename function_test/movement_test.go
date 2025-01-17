package functions_test

import (
	"bytes"
	"os"
	"testing"

	"lem-in/functions"
)

// TestAntsMoves tests the AntsMoves function
func TestAntsMoves(t *testing.T) {
	// Create a buffer to capture output
	buf := new(bytes.Buffer)

	// Backup the original os.Stdout
	originalStdout := os.Stdout

	// Replace os.Stdout with the buffer to capture output
	// os.Stdout = buf
	defer func() { os.Stdout = originalStdout }()

	t.Run("Test movement of 3 ants", func(t *testing.T) {
		paths := [][]string{
			{"start", "room1", "room2", "end"},
		}
		ants := 3

		// Clear buffer before the test
		buf.Reset()

		// Call the AntsMoves function
		functions.AntsMoves(paths, ants)

		// Expected output (adjust to match your implementation)
		expected := "L1-room1 L2-room1 L3-room1\nL1-room2 L2-room2 L3-room2\nL1-end L2-end L3-end\n"

		// Check if the captured output matches the expected output
		actual := buf.String()
		if actual != expected {
			t.Fatalf("Expected:\n%s\nGot:\n%s", expected, actual)
		}
	})

	t.Run("Test movement of 1 ant", func(t *testing.T) {
		paths := [][]string{
			{"start", "room1", "end"},
		}
		ants := 1

		// Clear buffer before the test
		buf.Reset()

		// Call the AntsMoves function
		functions.AntsMoves(paths, ants)

		// Expected output (adjust to match your implementation)
		expected := "L1-room1\nL1-end\n"

		// Check if the captured output matches the expected output
		actual := buf.String()
		if actual != expected {
			t.Fatalf("Expected:\n%s\nGot:\n%s", expected, actual)
		}
	})

	t.Run("Test no movement", func(t *testing.T) {
		paths := [][]string{
			{"start", "end"},
		}
		ants := 0

		// Clear buffer before the test
		buf.Reset()

		// Call the AntsMoves function
		functions.AntsMoves(paths, ants)

		// Expected output: no output for zero ants
		expected := ""

		// Check if no output is produced
		actual := buf.String()
		if actual != expected {
			t.Fatalf("Expected no output, but got:\n%s", actual)
		}
	})
}
