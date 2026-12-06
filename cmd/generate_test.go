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
package cmd

import (
	"bytes"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestGenerateCommand(t *testing.T) {
	flags := generateCmd.Flags()
	var output bytes.Buffer
	generateCmd.SetOut(&output)
	t.Cleanup(func() {
		generateCmd.SetOut(nil)
		for name, value := range map[string]string{
			"count": "100", "vendor": "", "oui-file": "", "upper": "false", "lower": "false",
			"delimiter": "=", "group-size": "0", "output-file": "", "append": "false",
		} {
			flags.Set(name, value)
			flags.Lookup(name).Changed = false
		}
	})
	if err := generateCmd.RunE(generateCmd, nil); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 100 {
		t.Fatalf("default produced %d addresses", len(lines))
	}
	output.Reset()
	if err := flags.Parse([]string{"-n", "5", "-u", "-d", ".", "-g", "4"}); err != nil {
		t.Fatal(err)
	}
	if err := generateCmd.RunE(generateCmd, nil); err != nil {
		t.Fatal(err)
	}
	lines = strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("produced %d addresses", len(lines))
	}
	for _, line := range lines {
		if !regexp.MustCompile(`^[0-9A-F]{4}\.[0-9A-F]{4}\.[0-9A-F]{4}$`).MatchString(line) {
			t.Fatalf("unexpected formatted address %q", line)
		}
	}
	flags.Set("delimiter", "invalid")
	if err := generateCmd.RunE(generateCmd, nil); err == nil {
		t.Fatal("expected invalid delimiter error")
	}
	flags.Set("delimiter", "=")
	flags.Set("group-size", "3")
	if err := generateCmd.RunE(generateCmd, nil); err == nil {
		t.Fatal("expected invalid group size error")
	}
}

func TestGenerateVendorSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "oui.csv")
	csv := "Registry,Assignment,Organization Name,Organization Address\n" +
		"MA-L,001122,Acme Networks,Somewhere\n" +
		"MA-L,0C2233,ACME Devices,Elsewhere\n" +
		"MA-L,ACDE48,Other,Acme Street\n"
	if err := os.WriteFile(path, []byte(csv), 0600); err != nil {
		t.Fatal(err)
	}
	var warning bytes.Buffer
	prefixes, err := vendorPrefixes(&warning, path, "acMe")
	if err != nil || len(prefixes) != 2 || prefixes[0] != "001122" || prefixes[1] != "0C2233" {
		t.Fatalf("prefixes = %v, error %v", prefixes, err)
	}
	if _, err := vendorPrefixes(&warning, path, "missing"); err == nil {
		t.Fatal("expected unknown vendor error")
	}
	if _, err := vendorPrefixes(&warning, path+".missing", "acme"); err == nil || !strings.Contains(err.Error(), "updatedb") {
		t.Fatalf("expected missing database error, got %v", err)
	}

	flags := generateCmd.Flags()
	for name, value := range map[string]string{"vendor": "acme", "oui-file": path, "count": "20"} {
		if err := flags.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	var output bytes.Buffer
	generateCmd.SetOut(&output)
	t.Cleanup(func() {
		generateCmd.SetOut(nil)
		for name, value := range map[string]string{"vendor": "", "oui-file": "", "count": "100"} {
			flags.Set(name, value)
			flags.Lookup(name).Changed = false
		}
	})
	if err := generateCmd.RunE(generateCmd, nil); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 20 {
		t.Fatalf("produced %d addresses", len(lines))
	}
	for _, line := range lines {
		parsed, err := net.ParseMAC(line)
		if err != nil || len(parsed) != 6 || !(strings.HasPrefix(line, "00:11:22:") || strings.HasPrefix(line, "0c:22:33:")) {
			t.Fatalf("invalid vendor address %q, error %v", line, err)
		}
	}
}

func TestGenerateInvalidCountDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	viper.Set("generate.count", "bad")
	flags := generateCmd.Flags()
	flags.Set("output-file", path)
	t.Cleanup(func() {
		viper.Set("generate.count", nil)
		flags.Set("output-file", "")
		flags.Lookup("output-file").Changed = false
	})
	if err := generateCmd.RunE(generateCmd, nil); err == nil {
		t.Fatal("expected invalid count error")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
		t.Fatalf("output = %q, error %v", data, err)
	}
}
