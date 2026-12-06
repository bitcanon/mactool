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
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func TestUpdateDBCommand(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Registry,Assignment,Organization Name,Organization Address\nMA-L,001122,Example,Somewhere\n")
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "oui.csv")
	flags := updateDBCmd.Flags()
	if err := flags.Parse([]string{"-O", path, "--oui-url", server.URL}); err != nil {
		t.Fatal(err)
	}
	var output, progress bytes.Buffer
	updateDBCmd.SetOut(&output)
	updateDBCmd.SetErr(&progress)
	updateDBCmd.SetContext(context.Background())
	t.Cleanup(func() {
		updateDBCmd.SetOut(nil)
		updateDBCmd.SetErr(nil)
		for _, name := range []string{"oui-file", "oui-url"} {
			flags.Set(name, "")
			flags.Lookup(name).Changed = false
		}
	})
	if err := updateDBCmd.RunE(updateDBCmd, nil); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "001122") {
		t.Fatalf("database = %q, error %v", data, err)
	}
	if !strings.Contains(output.String(), path) {
		t.Fatalf("missing output path: %q", output.String())
	}
	if !strings.Contains(progress.String(), "100%") || strings.Contains(output.String(), "Download Progress") {
		t.Fatalf("progress = %q, output = %q", progress.String(), output.String())
	}
}

func TestUpdateDBUsesLookupConfiguration(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Registry,Assignment,Organization Name,Organization Address\nMA-L,001122,Example,Somewhere\n")
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "configured.csv")
	for key, value := range map[string]string{"lookup.oui-file": path, "lookup.oui-url": server.URL} {
		key := key
		old := viper.Get(key)
		viper.Set(key, value)
		t.Cleanup(func() { viper.Set(key, old) })
	}
	updateDBCmd.SetContext(context.Background())
	updateDBCmd.SetOut(&bytes.Buffer{})
	t.Cleanup(func() { updateDBCmd.SetOut(nil) })
	if err := updateDBCmd.RunE(updateDBCmd, nil); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "001122") {
		t.Fatalf("configured database = %q, error %v", data, err)
	}
}

func TestLookupDatabaseAgeWarnings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "oui.csv")
	input := filepath.Join(dir, "input")
	output := filepath.Join(dir, "output")
	if err := os.WriteFile(path, []byte("Registry,Assignment,Organization Name,Organization Address\nMA-L,001122,Example,Somewhere\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, []byte("00:11:22:33:44:55"), 0600); err != nil {
		t.Fatal(err)
	}
	modified := time.Now().Add(-31 * 24 * time.Hour)
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
	settings := map[string]interface{}{
		"lookup.oui-file": path, "lookup.input-file": input, "lookup.output-file": output,
		"lookup.reminder-days": 30, "lookup.append": false,
		"lookup-vendor.assignment": false, "lookup-vendor.organization": false, "lookup-vendor.address": false,
	}
	for key, value := range settings {
		key := key
		old := viper.Get(key)
		viper.Set(key, value)
		t.Cleanup(func() { viper.Set(key, old) })
	}
	for _, tt := range []struct {
		name string
		cmd  *cobra.Command
		args []string
		want string
	}{
		{"mac", lookupCmd, nil, "00:11:22:33:44:55 (Example)\n"},
		{"vendor", lookupVendorCmd, []string{"Example"}, "001122 Example\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			tt.cmd.SetErr(&stderr)
			defer tt.cmd.SetErr(nil)
			if err := tt.cmd.RunE(tt.cmd, tt.args); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(output)
			if err != nil || string(data) != tt.want || !strings.Contains(stderr.String(), "mactool updatedb") {
				t.Fatalf("output %q, warning %q, error %v", data, stderr.String(), err)
			}
		})
	}
}

func TestWarnDatabaseAge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "oui.csv")
	if err := os.WriteFile(path, []byte("database"), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	t.Cleanup(func() { viper.Set("lookup.reminder-days", nil) })
	tests := []struct {
		name        string
		age         time.Duration
		setting     interface{}
		wantWarning bool
		wantError   bool
	}{
		{"fresh", 29 * 24 * time.Hour, 30, false, false},
		{"threshold", 30 * 24 * time.Hour, 30, true, false},
		{"custom threshold", 31 * 24 * time.Hour, 90, false, false},
		{"disabled", 100 * 24 * time.Hour, 0, false, false},
		{"future", -24 * time.Hour, 30, false, false},
		{"negative", 31 * 24 * time.Hour, -1, false, true},
		{"invalid", 31 * 24 * time.Hour, "bad", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modified := time.Now().Add(-tt.age)
			if err := os.Chtimes(path, modified, modified); err != nil {
				t.Fatal(err)
			}
			viper.Set("lookup.reminder-days", tt.setting)
			var output bytes.Buffer
			err := warnDatabaseAge(&output, file)
			if (err != nil) != tt.wantError || strings.Contains(output.String(), "mactool updatedb") != tt.wantWarning {
				t.Fatalf("warning = %q, error = %v", output.String(), err)
			}
		})
	}
}
