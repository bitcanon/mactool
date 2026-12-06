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
package mac

import (
	"bytes"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
)

func TestGenerateMacAddresses(t *testing.T) {
	tests := []struct {
		name     string
		prefixes []string
	}{
		{"local", nil},
		{"vendor", []string{"001122", "0c2233", "001122"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addresses, err := GenerateMacAddresses(1000, tt.prefixes)
			if err != nil {
				t.Fatal(err)
			}
			seen := make(map[string]bool)
			for _, address := range addresses {
				parsed, err := net.ParseMAC(address)
				if err != nil || len(parsed) != 6 || seen[address] {
					t.Fatalf("invalid or duplicate address %q, error %v", address, err)
				}
				seen[address] = true
				if tt.prefixes == nil && parsed[0]&3 != 2 {
					t.Fatalf("address is not locally administered unicast: %s", address)
				}
				if tt.prefixes != nil && !strings.HasPrefix(address, "00:11:22:") && !strings.HasPrefix(address, "0c:22:33:") {
					t.Fatalf("unexpected vendor prefix: %s", address)
				}
			}
			if len(seen) != 1000 {
				t.Fatalf("got %d unique addresses", len(seen))
			}
		})
	}
}

func TestGenerateMacAddressesDuplicateAndEntropyError(t *testing.T) {
	random := bytes.NewReader([]byte{1, 2, 3, 1, 2, 3, 4, 5, 6})
	addresses, err := generateMacAddresses(2, []string{"001122"}, random)
	if err != nil || len(addresses) != 2 || addresses[0] != "00:11:22:01:02:03" || addresses[1] != "00:11:22:04:05:06" {
		t.Fatalf("addresses = %v, error %v", addresses, err)
	}
	_, err = generateMacAddresses(2, []string{"001122"}, bytes.NewReader([]byte{1, 2, 3, 1, 2, 3}))
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected random source error, got %v", err)
	}
}

func TestGenerateMacAddressesInvalidInput(t *testing.T) {
	for _, count := range []int{0, -1, MaxGenerateCount + 1} {
		if _, err := GenerateMacAddresses(count, nil); err == nil {
			t.Errorf("expected error for count %d", count)
		}
	}
	for _, prefix := range []string{"bad", "00112g", "011122", "021122"} {
		if _, err := GenerateMacAddresses(1, []string{prefix}); err == nil {
			t.Errorf("expected error for prefix %q", prefix)
		}
	}
}
