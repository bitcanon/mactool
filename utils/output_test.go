/*
Copyright © 2027 Mikael Schultz <bitcanon@proton.me>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package utils_test

import (
	"os"
	"testing"

	"github.com/bitcanon/mactool/utils"
)

// TestGetOutputStream tests the GetOutputStream function
func TestGetOutputStream(t *testing.T) {
	// Write to stdout
	t.Run("WriteToStdout", func(t *testing.T) {
		outStream, err := utils.GetOutputStream("", false)
		if err != nil {
			t.Errorf("Expected no error, but got: %v", err)
		}
		if outStream != os.Stdout {
			t.Errorf("Expected stdout, but got: %v", outStream)
		}
	})

	// Write to file, overwrite
	t.Run("CreateNewFile", func(t *testing.T) {
		tempFile, err := os.CreateTemp("", "test")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		defer os.Remove(tempFile.Name())

		outStream, err := utils.GetOutputStream(tempFile.Name(), false)
		if err != nil {
			t.Errorf("Expected no error, but got: %v", err)
		}
		if outStream == nil {
			t.Errorf("Expected non-nil output stream")
		}
		defer outStream.Close()
	})

	// Write to file, append
	t.Run("AppendToFile", func(t *testing.T) {
		tempFile, err := os.CreateTemp("", "test")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		defer os.Remove(tempFile.Name())

		outStream, err := utils.GetOutputStream(tempFile.Name(), true)
		if err != nil {
			t.Errorf("Expected no error, but got: %v", err)
		}
		if outStream == nil {
			t.Errorf("Expected non-nil output stream")
		}
		defer outStream.Close()
	})

	// Invalid filename
	t.Run("InvalidFilename", func(t *testing.T) {
		outStream, err := utils.GetOutputStream("/invalid/path", false)
		if err == nil {
			t.Errorf("Expected error, but got nil")
		}
		if outStream != nil {
			t.Errorf("Expected nil output stream")
		}
	})
}
