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
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"net"
)

// MaxGenerateCount limits the memory used for per-invocation uniqueness.
const MaxGenerateCount = 100000

// GenerateMacAddresses returns unique EUI-48 addresses in lowercase colon format.
// With no prefixes, addresses are locally administered unicast addresses.
// Prefixes must be six hexadecimal digits for globally administered unicast OUIs.
// Uniqueness is limited to this call; it is not guaranteed across calls or devices.
func GenerateMacAddresses(count int, prefixes []string) ([]string, error) {
	return generateMacAddresses(count, prefixes, rand.Reader)
}

func generateMacAddresses(count int, prefixes []string, random io.Reader) ([]string, error) {
	if count < 1 || count > MaxGenerateCount {
		return nil, fmt.Errorf("count must be between 1 and %d", MaxGenerateCount)
	}
	uniquePrefixes := make(map[[3]byte]bool)
	var parsed [][3]byte
	for _, prefix := range prefixes {
		bytes, err := hex.DecodeString(prefix)
		if err != nil || len(bytes) != 3 {
			return nil, fmt.Errorf("invalid OUI %q: expected six hexadecimal digits", prefix)
		}
		if bytes[0]&3 != 0 {
			return nil, fmt.Errorf("invalid vendor OUI %q: expected globally administered unicast", prefix)
		}
		key := [3]byte{bytes[0], bytes[1], bytes[2]}
		if !uniquePrefixes[key] {
			uniquePrefixes[key] = true
			parsed = append(parsed, key)
		}
	}

	seen := make(map[[6]byte]struct{}, count)
	addresses := make([]string, 0, count)
	for len(addresses) < count {
		var address [6]byte
		if len(parsed) == 0 {
			if _, err := io.ReadFull(random, address[:]); err != nil {
				return nil, fmt.Errorf("generate random MAC address: %w", err)
			}
			address[0] = address[0]&0xfc | 0x02
		} else {
			index := 0
			if len(parsed) > 1 {
				n, err := rand.Int(random, big.NewInt(int64(len(parsed))))
				if err != nil {
					return nil, fmt.Errorf("select random vendor OUI: %w", err)
				}
				index = int(n.Int64())
			}
			copy(address[:3], parsed[index][:])
			if _, err := io.ReadFull(random, address[3:]); err != nil {
				return nil, fmt.Errorf("generate random MAC address: %w", err)
			}
		}
		if _, exists := seen[address]; exists {
			continue
		}
		seen[address] = struct{}{}
		addresses = append(addresses, net.HardwareAddr(address[:]).String())
	}
	return addresses, nil
}
