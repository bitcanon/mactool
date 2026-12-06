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
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRedactCommandStdinAndArguments(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "output")
	flags := redactCmd.Flags()
	if err := flags.Set("output-file", output); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		flags.Set("output-file", "")
		flags.Lookup("output-file").Changed = false
	})

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := w.WriteString("piped 001122334455\n\n"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = oldStdin })

	if err := redactCmd.RunE(redactCmd, []string{"argument", "00:11:22:33:44:55"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "argument **:**:**:**:**:**\n" {
		t.Fatalf("argument output %q, error %v", data, err)
	}
	if err := redactCmd.RunE(redactCmd, nil); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(output)
	if err != nil || string(data) != "piped ************\n\n" {
		t.Fatalf("stdin output %q, error %v", data, err)
	}
}

func TestRedactCommandFilesAndValidation(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	output := filepath.Join(dir, "output")
	if err := os.WriteFile(input, []byte("00:11:22:33:44:55\r\n\n"), 0600); err != nil {
		t.Fatal(err)
	}

	flags := redactCmd.Flags()
	for name, value := range map[string]string{"input-file": input, "output-file": output, "part": "uid"} {
		if err := flags.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for name, value := range map[string]string{"input-file": "", "output-file": "", "part": "all", "append": "false"} {
			flags.Set(name, value)
			flags.Lookup(name).Changed = false
		}
	})
	if err := redactCmd.RunE(redactCmd, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "00:11:22:**:**:**\r\n\n" {
		t.Fatalf("output %q, error %v", data, err)
	}
	if err := flags.Set("append", "true"); err != nil {
		t.Fatal(err)
	}
	if err := redactCmd.RunE(redactCmd, nil); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(output)
	if err != nil || string(data) != "00:11:22:**:**:**\r\n\n00:11:22:**:**:**\r\n\n" {
		t.Fatalf("appended output %q, error %v", data, err)
	}
	flags.Set("append", "false")
	flags.Set("part", "bad")
	if err := redactCmd.RunE(redactCmd, nil); err == nil {
		t.Fatal("expected invalid part error")
	}
	data, err = os.ReadFile(output)
	if err != nil || string(data) != "00:11:22:**:**:**\r\n\n00:11:22:**:**:**\r\n\n" {
		t.Fatalf("invalid part modified output: %q, error %v", data, err)
	}
	flags.Set("part", "all")
	flags.Set("input-file", filepath.Join(dir, "missing"))
	if err := redactCmd.RunE(redactCmd, nil); err == nil {
		t.Fatal("expected input file error")
	}
}

func TestRedactCommandOptions(t *testing.T) {
	output := filepath.Join(t.TempDir(), "output")
	flags := redactCmd.Flags()
	for name, value := range map[string]string{"output-file": output, "mask-char": "Q"} {
		if err := flags.Set(name, value); err != nil {
			t.Fatal(err)
		}

	}
	t.Cleanup(func() {
		for name, value := range map[string]string{"output-file": "", "mask-char": "*", "randomize": "false"} {
			flags.Set(name, value)
			flags.Lookup(name).Changed = false
		}
	})
	if err := redactCmd.RunE(redactCmd, []string{"001a.ca13.bb23"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "qqqq.qqqq.qqqq\n" {
		t.Fatalf("masked output %q, error %v", data, err)
	}
	flags.Set("mask-char", "too long")
	if err := redactCmd.RunE(redactCmd, []string{"001a.ca13.bb23"}); err == nil {
		t.Fatal("expected invalid mask error")
	}
	data, err = os.ReadFile(output)
	if err != nil || string(data) != "qqqq.qqqq.qqqq\n" {
		t.Fatalf("invalid mask modified output: %q, error %v", data, err)
	}
	flags.Set("randomize", "true")
	if err := redactCmd.RunE(redactCmd, []string{"001a.ca13.bb23"}); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(output)
	if err != nil || !regexp.MustCompile(`^[0-9a-f]{4}\.[0-9a-f]{4}\.[0-9a-f]{4}\n$`).Match(data) || strings.TrimSpace(string(data)) == "001a.ca13.bb23" {
		t.Fatalf("randomized output %q, error %v", data, err)
	}
}

func TestRedactCommandShortOptions(t *testing.T) {
	output := filepath.Join(t.TempDir(), "output")
	flags := redactCmd.Flags()
	t.Cleanup(func() {
		for name, value := range map[string]string{"output-file": "", "mask-char": "*", "part": "all", "randomize": "false"} {
			flags.Set(name, value)
			flags.Lookup(name).Changed = false
		}
	})
	if err := flags.Parse([]string{"-m", "X", "-p", "uid", "-o", output}); err != nil {
		t.Fatal(err)
	}
	if err := redactCmd.RunE(redactCmd, []string{"001a.ca13.bb23"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "001a.caxx.xxxx\n" {
		t.Fatalf("short mask and part options: output %q, error %v", data, err)
	}
	if err := flags.Parse([]string{"-r"}); err != nil {
		t.Fatal(err)
	}
	if err := redactCmd.RunE(redactCmd, []string{"001a.ca13.bb23"}); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(output)
	if err != nil || !regexp.MustCompile(`^001a\.ca[0-9a-f]{2}\.[0-9a-f]{4}\n$`).Match(data) || string(data) == "001a.ca13.bb23\n" {
		t.Fatalf("short randomize option: output %q, error %v", data, err)
	}
}
