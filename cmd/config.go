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
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var defaultConfig = fmt.Sprintf(`# MAC Tool configuration.
# Edit values below; command-line flags and environment variables take precedence.
# Paths must be absolute or relative to the current working directory.

# Show diagnostic configuration information.
debug: false

extract:
  # When both are true, ascending order takes precedence.
  sort-asc: false
  sort-desc: false
  input-file: ""
  output-file: ""
  append: false

format:
  # When both are true, upper takes precedence.
  upper: false
  lower: false
  # "=" keeps the original separator; use ":", "-", ".", or "" to change it.
  delimiter: "="
  # 0 keeps the original grouping; other options are 2, 4, and 6.
  group-size: 0
  input-file: ""
  output-file: ""
  append: false

generate:
  # Generate 1 to 100000 addresses per invocation.
  count: %d
  # Match vendor names case-insensitively; empty generates local addresses.
  vendor: ""
  # Empty uses lookup.oui-file.
  oui-file: ""
  upper: false
  lower: false
  # "=" keeps the default colon separator; use ":", "-", ".", or "".
  delimiter: "="
  # 0 keeps the default grouping of 2; other options are 2, 4, and 6.
  group-size: 0
  output-file: ""
  append: false

lookup:
  # By default, the database is stored in the user's application data directory.
  # Uncomment and set an actual path to override it.
  # oui-file: "/absolute/path/to/oui.csv"
  oui-url: %q
  # Warn when the database is this many days old; 0 disables the warning.
  reminder-days: %d
  suppress-unmatched: false
  # When both are true, ascending order takes precedence.
  sort-asc: false
  sort-desc: false
  input-file: ""
  output-file: ""
  append: false
  csv: false
  include: ""
  exclude: ""

lookup-vendor:
  # If all are false, search all fields.
  assignment: false
  organization: false
  address: false

redact:
  # all, oui, or uid
  part: "all"
  randomize: false
  mask-char: "*"
  input-file: ""
  output-file: ""
  append: false
`, defaultGenerateCount, defaultOUIURL, defaultReminderDays)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage the configuration file",
}

var configInitCmd = &cobra.Command{
	Use:          "init",
	Short:        "Create an editable default configuration file",
	Long:         "Create a YAML configuration file at ~/.mactool.yaml or at the path specified by --config. Existing files are not replaced unless --force is used.",
	Example:      "  mactool config init\n  mactool --config ./mactool.yaml config init\n  mactool config init --force",
	Args:         cobra.NoArgs,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		path := cfgFile
		if path == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("find home directory: %w", err)
			}
			path = filepath.Join(home, ".mactool.yaml")
			if err := checkOtherDefaultConfigs(home); err != nil {
				return err
			}
		}
		ext := filepath.Ext(path)
		if ext != ".yaml" && ext != ".yml" {
			return fmt.Errorf("configuration path must end in .yaml or .yml")
		}
		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			return err
		}
		if err := writeDefaultConfig(path, force); err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Configuration file created: %s\n", path)
		return err
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configInitCmd)
	configInitCmd.Flags().Bool("force", false, "replace an existing configuration file")
}

func checkOtherDefaultConfigs(home string) error {
	extensions := append(append([]string{}, viper.SupportedExts...), "")
	for _, extension := range extensions {
		if extension == "yaml" {
			continue
		}
		name := ".mactool"
		if extension != "" {
			name += "." + extension
		}
		path := filepath.Join(home, name)
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect configuration path: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("another default configuration exists: %s; use --config to choose a file explicitly", path)
		}
	}
	return nil
}

func writeDefaultConfig(path string, force bool) error {
	if !force {
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("configuration file already exists: %s (use --force to replace it)", path)
		}
		if err != nil {
			return fmt.Errorf("create configuration file: %w", err)
		}
		if err := writeConfigContents(file); err != nil {
			removeErr := os.Remove(path)
			return errors.Join(err, removeErr)
		}
		return nil
	}

	mode := os.FileMode(0600)
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("cannot replace non-regular configuration file: %s", path)
		}
		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect configuration file: %w", err)
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".mactool-config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary configuration file: %w", err)
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(mode); err != nil {
		return errors.Join(fmt.Errorf("set configuration permissions: %w", err), file.Close())
	}
	if err := writeConfigContents(file); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace configuration file: %w", err)
	}
	return nil
}

func writeConfigContents(file *os.File) error {
	_, writeErr := file.WriteString(defaultConfig)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("write configuration file: %w", err)
	}
	return nil
}
