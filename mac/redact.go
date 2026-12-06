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
	"crypto/rand"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"unicode"
)

var redactionPattern = func() *regexp.Regexp {
	patterns := make([]string, 0, len(macSystems)+1)
	for _, system := range macSystems {
		patterns = append(patterns, macPattern(system.groupCount, system.groupSize))
	}
	patterns = append(patterns, `[a-fA-F0-9]{16}|[a-fA-F0-9]{12}`)
	return regexp.MustCompile(strings.Join(patterns, "|"))
}()

var ipCandidatePattern = regexp.MustCompile(`[a-fA-F0-9:.]+`)

func isWordByte(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_'
}

// RedactOptions controls how MAC addresses are redacted.
type RedactOptions struct {
	Part      string
	MaskChar  rune
	Randomize bool
}

// RedactMacAddresses replaces the selected portion of each MAC address with asterisks.
// The part must be "all", "oui", or "uid". Separators and other text are preserved.
func RedactMacAddresses(input, part string) (string, error) {
	return RedactMacAddressesWithOptions(input, RedactOptions{Part: part, MaskChar: '*'})
}

// RedactMacAddressesWithOptions masks or randomizes the selected address portion.
func RedactMacAddressesWithOptions(input string, options RedactOptions) (string, error) {
	if options.Part != "all" && options.Part != "oui" && options.Part != "uid" {
		return "", fmt.Errorf("invalid redaction part %q: must be all, oui, or uid", options.Part)
	}
	if !options.Randomize && (options.MaskChar == 0 || unicode.IsControl(options.MaskChar) || !unicode.IsGraphic(options.MaskChar)) {
		return "", fmt.Errorf("mask character must be a single printable character")
	}

	var ipv6Spans [][]int
	for _, span := range ipCandidatePattern.FindAllStringIndex(input, -1) {
		candidate := strings.Trim(input[span[0]:span[1]], ".")
		addr, err := netip.ParseAddr(candidate)
		if err != nil && strings.HasPrefix(candidate, ":") && !strings.HasPrefix(candidate, "::") {
			candidate = candidate[1:]
			addr, err = netip.ParseAddr(candidate)
		}
		if err != nil && strings.HasSuffix(candidate, ":") && !strings.HasSuffix(candidate, "::") {
			addr, err = netip.ParseAddr(candidate[:len(candidate)-1])
		}
		if err == nil && addr.Is6() {
			ipv6Spans = append(ipv6Spans, span)
		}
	}

	var result strings.Builder
	last := 0
	ipIndex := 0
	for _, match := range redactionPattern.FindAllStringIndex(input, -1) {
		start, end := match[0], match[1]
		for ipIndex < len(ipv6Spans) && ipv6Spans[ipIndex][1] <= start {
			ipIndex++
		}
		if ipIndex < len(ipv6Spans) && ipv6Spans[ipIndex][0] < end {
			continue
		}
		address := input[start:end]
		// Avoid treating a substring of a longer identifier as an unseparated MAC.
		if !strings.ContainsAny(address, ":-.") &&
			(start > 0 && isWordByte(input[start-1]) || end < len(input) && isWordByte(input[end])) {
			continue
		}
		lowercase := strings.ContainsAny(address, "abcdef") && !strings.ContainsAny(address, "ABCDEF")
		mask := options.MaskChar
		hex := "0123456789ABCDEF"
		if lowercase {
			mask = unicode.ToLower(mask)
			hex = "0123456789abcdef"
		} else {
			mask = unicode.ToUpper(mask)
		}
		selected := make([]byte, 0, 16)
		digits := 0
		for i := 0; i < len(address); i++ {
			c := address[i]
			if c == ':' || c == '-' || c == '.' {
				continue
			}
			if options.Part == "all" || options.Part == "oui" && digits < 6 || options.Part == "uid" && digits >= 6 {
				selected = append(selected, c)
			}
			digits++
		}
		random := make([]byte, len(selected))
		if options.Randomize {
			// Retry if the randomized portion would be identical to the input.
			for {
				if _, err := rand.Read(random); err != nil {
					return "", fmt.Errorf("randomize MAC address: %w", err)
				}
				same := true
				for i, b := range random {
					if unicode.ToLower(rune(hex[b&15])) != unicode.ToLower(rune(selected[i])) {
						same = false
						break
					}
				}
				if !same {
					break
				}
			}
		}
		result.WriteString(input[last:start])
		digits = 0
		replaced := 0
		for i := 0; i < len(address); i++ {
			c := address[i]
			if c == ':' || c == '-' || c == '.' {
				result.WriteByte(c)
				continue
			}
			if options.Part == "all" || options.Part == "oui" && digits < 6 || options.Part == "uid" && digits >= 6 {
				if options.Randomize {
					result.WriteByte(hex[random[replaced]&15])
				} else {
					result.WriteRune(mask)
				}
				replaced++
			} else {
				result.WriteByte(c)
			}
			digits++
		}
		last = end
	}
	result.WriteString(input[last:])
	return result.String(), nil
}
