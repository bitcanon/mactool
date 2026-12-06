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
	"testing"

	"github.com/bitcanon/mactool/utils"
)

// TestConvertStringSliceToCSV tests the ConvertStringSliceToCSV function
// using values containing characters that need to be escaped in CSV
func TestConvertStringSliceToCSV(t *testing.T) {
	// Setup test cases
	testCases := []struct {
		name     string
		input    []string
		expected string
	}{
		{
			name:     "EmptyInput",
			input:    []string{},
			expected: "",
		},
		{
			name:     "SingleValue",
			input:    []string{"value1"},
			expected: "value1\n",
		},
		{
			name:     "MultipleValues",
			input:    []string{"value1", "value2", "value3"},
			expected: "value1,value2,value3\n",
		},
		{
			name:     "MultipleValuesWithCommas",
			input:    []string{"value1", "value,2", "value3"},
			expected: "value1,\"value,2\",value3\n",
		},
		{
			name:     "MultipleValuesWithQuotes",
			input:    []string{"value1", "value\"2", "value3"},
			expected: "value1,\"value\"\"2\",value3\n",
		},
		{
			name:     "MultipleValuesWithQuotesAndCommas",
			input:    []string{"value1", "value,\"2", "value3"},
			expected: "value1,\"value,\"\"2\",value3\n",
		},
	}

	// Loop through test cases
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Convert the string slice to CSV
			csvFormatted, err := utils.ConvertStringSliceToCSV(testCase.input)
			if err != nil {
				t.Errorf("unexpected error: %s", err)
			}

			// Check if the CSV-formatted string matches the expected string
			if csvFormatted != testCase.expected {
				t.Errorf("expected:\n'%s'\ngot:\n'%s'", testCase.expected, csvFormatted)
			}
		})
	}
}
