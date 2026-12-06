package utils_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bitcanon/mactool/utils"
	"github.com/spf13/viper"
)

func TestPrintConfigInfo(t *testing.T) {
	tests := []struct {
		name        string
		config      bool
		wantMessage string
	}{
		{"missing", false, " No configuration file exists.\n\nConfiguration file variables loaded:\n No variables defined.\n"},
		{"present", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viper.Reset()
			t.Cleanup(viper.Reset)
			dir := t.TempDir()
			path := filepath.Join(dir, ".mactool.yaml")
			if tt.config {
				if err := os.WriteFile(path, []byte("example: value\n"), 0600); err != nil {
					t.Fatal(err)
				}
				tt.wantMessage = " " + path + "\n\nConfiguration file variables loaded:\n example : value\n"
			}
			viper.SetConfigName(".mactool")
			viper.SetConfigType("yaml")
			viper.AddConfigPath(dir)
			err := viper.ReadInConfig()
			if tt.config && err != nil {
				t.Fatal(err)
			}
			if !tt.config && err == nil {
				t.Fatal("expected a missing config file")
			}
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			previous := os.Stdout
			os.Stdout = writer
			t.Cleanup(func() { os.Stdout = previous })
			utils.PrintConfigInfo()
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			os.Stdout = previous
			output, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			want := "Configuration file path: \n" + tt.wantMessage
			if !strings.HasPrefix(string(output), want) {
				t.Fatalf("output = %q; want prefix %q", output, want)
			}
		})
	}
}
