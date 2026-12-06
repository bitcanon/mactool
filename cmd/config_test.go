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
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func TestDefaultConfigMatchesCommandDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := writeDefaultConfig(path, false); err != nil {
		t.Fatal(err)
	}
	config := viper.New()
	config.SetConfigFile(path)
	if err := config.ReadInConfig(); err != nil {
		t.Fatalf("generated YAML is invalid: %v", err)
	}
	groups := []struct {
		prefix string
		cmd    *cobra.Command
		flags  []string
	}{
		{"", rootCmd, []string{"debug"}},
		{"extract.", extractCmd, []string{"sort-asc", "sort-desc", "input-file", "output-file", "append"}},
		{"format.", formatCmd, []string{"upper", "lower", "delimiter", "group-size", "input-file", "output-file", "append"}},
		{"generate.", generateCmd, []string{"count", "vendor", "oui-file", "upper", "lower", "delimiter", "group-size", "output-file", "append"}},
		{"lookup.", lookupCmd, []string{"suppress-unmatched", "sort-asc", "sort-desc", "input-file", "output-file", "append", "csv", "include", "exclude"}},
		{"lookup-vendor.", lookupVendorCmd, []string{"assignment", "organization", "address"}},
		{"redact.", redactCmd, []string{"part", "randomize", "mask-char", "input-file", "output-file", "append"}},
	}
	for _, group := range groups {
		for _, name := range group.flags {
			key := group.prefix + name
			flag := group.cmd.Flag(name)
			if flag == nil {
				t.Fatalf("flag for %s not found", key)
			}
			if !config.IsSet(key) || config.GetString(key) != flag.DefValue {
				t.Errorf("%s = %q; want flag default %q", key, config.GetString(key), flag.DefValue)
			}
		}
	}
	if config.IsSet("lookup.oui-file") {
		t.Error("default database path should remain platform-dependent")
	}
	if config.GetString("lookup.oui-url") != defaultOUIURL || config.GetInt("lookup.reminder-days") != defaultReminderDays {
		t.Error("unexpected database defaults")
	}
}

func TestWriteDefaultConfigProtectsExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("my settings\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeDefaultConfig(path, false); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("expected overwrite error, got %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "my settings\n" {
		t.Fatalf("existing file = %q, error %v", data, err)
	}
	if err := writeDefaultConfig(path, true); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(path)
	if err != nil || string(data) != defaultConfig {
		t.Fatalf("replacement = %q, error %v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("file mode = %v, error %v", info, err)
	}
}

func TestWriteDefaultConfigRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.yaml")
	path := filepath.Join(dir, "link.yaml")
	if err := os.WriteFile(target, []byte("my settings\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := writeDefaultConfig(path, true); err == nil {
		t.Fatal("expected symlink error")
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "my settings\n" {
		t.Fatalf("symlink target = %q, error %v", data, err)
	}
}

func TestConfigInitCommand(t *testing.T) {
	home := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
	} else {
		t.Setenv("HOME", home)
	}
	oldConfig := cfgFile
	t.Cleanup(func() {
		cfgFile = oldConfig
		configInitCmd.SetOut(nil)
		configInitCmd.Flags().Set("force", "false")
		configInitCmd.Flags().Lookup("force").Changed = false
	})
	cfgFile = ""
	var output bytes.Buffer
	configInitCmd.SetOut(&output)
	if err := configInitCmd.RunE(configInitCmd, nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".mactool.yaml")
	if _, err := os.Stat(path); err != nil || !strings.Contains(output.String(), path) {
		t.Fatalf("default path missing: output %q, error %v", output.String(), err)
	}
	cfgFile = filepath.Join(home, "custom.yml")
	if err := configInitCmd.RunE(configInitCmd, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cfgFile); err != nil {
		t.Fatal(err)
	}
	if err := configInitCmd.RunE(configInitCmd, nil); err == nil {
		t.Fatal("expected existing file error")
	}
	if err := configInitCmd.Flags().Set("force", "true"); err != nil {
		t.Fatal(err)
	}
	if err := configInitCmd.RunE(configInitCmd, nil); err != nil {
		t.Fatal(err)
	}
	cfgFile = filepath.Join(home, "custom.json")
	if err := configInitCmd.RunE(configInitCmd, nil); err == nil {
		t.Fatal("expected error for non-YAML path")
	}
	if _, err := os.Stat(cfgFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected non-YAML file: %v", err)
	}
	cfgFile = ""
	otherConfig := filepath.Join(home, ".mactool.yml")
	if err := os.WriteFile(otherConfig, []byte("my other settings\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := configInitCmd.RunE(configInitCmd, nil); err == nil || !strings.Contains(err.Error(), "--config") {
		t.Fatalf("expected alternative config error, got %v", err)
	}
	if data, err := os.ReadFile(otherConfig); err != nil || string(data) != "my other settings\n" {
		t.Fatalf("other config = %q, error %v", data, err)
	}
}
