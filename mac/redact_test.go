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
	"regexp"
	"strings"
	"testing"
)

func TestRedactMacAddresses(t *testing.T) {
	tests := []struct {
		name, input, part, want string
	}{
		{"full", "a 00:1A:2b:3C:4D:5E, b 001a.2b3c.4d5e\n", "all", "a **:**:**:**:**:**, b ****.****.****\n"},
		{"oui", "00-1A-2b-3C-4D-5E 001a.2b3c.4d5e 001a2b-3c4d5e", "oui", "**-**-**-3C-4D-5E ****.**3c.4d5e ******-3c4d5e"},
		{"uid", "00:1A:2b:3C:4D:5E 001a.2b3c.4d5e 001a2b-3c4d5e", "uid", "00:1A:2b:**:**:** 001a.2b**.**** 001a2b-******"},
		{"eui64", "02:00:5e:10:00:00:00:01 0200.5e10.0000.0001", "uid", "02:00:5e:10:00:00:00:01 0200.5e**.****.****"},
		{"bare", "001a2b3c4d5e 02005e1000000001", "all", "************ ****************"},
		{"bare boundaries", "z001a2b3c4d5e 001a2b3c4d5ez _001a2b3c4d5e 12345678901234567", "all", "z001a2b3c4d5e 001a2b3c4d5ez _001a2b3c4d5e 12345678901234567"},
		{"repeat and overlapping formats", "00:11:22:33:44:55 00:11:22:33:44:55:66:77 00:11:22:33:44:55", "all", "**:**:**:**:**:** 00:11:22:33:44:55:66:77 **:**:**:**:**:**"},
		{"different case", "001a.ca13.bb23 94-BD-BE-84-64-4F", "all", "****.****.**** **-**-**-**-**-**"},
		{"ipv6", "[2001:0db8:85a3:0000:0000:8a2e:0370:7334] 2001::00:11:22:33:44:55 fe80::a:b:c:d:e:f%eth0/64 ::ffff:192.0.2.128", "all", "[2001:0db8:85a3:0000:0000:8a2e:0370:7334] 2001::00:11:22:33:44:55 fe80::a:b:c:d:e:f%eth0/64 ::ffff:192.0.2.128"},
		{"ipv6 punctuation", "ip:2001::00:11:22:33:44:55: 00:11:22:33:44:55", "all", "ip:2001::00:11:22:33:44:55: **:**:**:**:**:**"},
		{"unchanged", "no address\r\n", "all", "no address\r\n"},
		{"empty", "", "all", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RedactMacAddresses(tt.input, tt.part)
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestRedactOptions(t *testing.T) {
	tests := []struct {
		input, part string
		mask        rune
		want        string
	}{
		{"001a.ca13.bb23", "all", 'Q', "qqqq.qqqq.qqqq"},
		{"94-BD-BE-84-64-4F", "uid", 'q', "94-BD-BE-QQ-QQ-QQ"},
		{"001a.ca13.bb23 94-BD-BE-84-64-4F", "all", 'X', "xxxx.xxxx.xxxx XX-XX-XX-XX-XX-XX"},
		{"00:11:22:33:44:55", "oui", '*', "**:**:**:33:44:55"},
		{"00:1a:2B:33:44:55", "all", 'x', "XX:XX:XX:XX:XX:XX"},
	}
	for _, tt := range tests {
		got, err := RedactMacAddressesWithOptions(tt.input, RedactOptions{Part: tt.part, MaskChar: tt.mask})
		if err != nil || got != tt.want {
			t.Errorf("got %q, %v; want %q", got, err, tt.want)
		}
	}
	if _, err := RedactMacAddressesWithOptions("00:11:22:33:44:55", RedactOptions{Part: "all", MaskChar: '\n'}); err == nil {
		t.Fatal("expected invalid mask error")
	}
}

func TestRandomizeMacAddresses(t *testing.T) {
	tests := []struct {
		input, part, pattern string
	}{
		{"001a.ca13.bb23", "all", `^[0-9a-f]{4}\.[0-9a-f]{4}\.[0-9a-f]{4}$`},
		{"94-BD-BE-84-64-4F", "oui", `^[0-9A-F]{2}-[0-9A-F]{2}-[0-9A-F]{2}-84-64-4F$`},
		{"94-BD-BE-84-64-4F", "uid", `^94-BD-BE-[0-9A-F]{2}-[0-9A-F]{2}-[0-9A-F]{2}$`},
	}
	for _, tt := range tests {
		got, err := RedactMacAddressesWithOptions(tt.input, RedactOptions{Part: tt.part, Randomize: true})
		if err != nil || !regexp.MustCompile(tt.pattern).MatchString(got) || strings.EqualFold(got, tt.input) {
			t.Errorf("input %q: got %q, %v; expected changed address matching %s", tt.input, got, err, tt.pattern)
		}
	}
}

func TestRedactMacAddressesInvalidPart(t *testing.T) {
	_, err := RedactMacAddresses("00:11:22:33:44:55", "bad")
	if err == nil || !strings.Contains(err.Error(), "invalid redaction part") {
		t.Fatalf("expected invalid part error, got %v", err)
	}
}
