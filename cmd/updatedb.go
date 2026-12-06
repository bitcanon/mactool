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
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/bitcanon/mactool/oui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var updateDBCmd = &cobra.Command{
	Use:          "updatedb",
	Short:        "Download the latest OUI database",
	Long:         "Download and validate the IEEE OUI database before replacing the local copy. Uses lookup.oui-file and lookup.oui-url from the configuration unless overridden by flags.",
	Args:         cobra.NoArgs,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		path := viper.GetString("lookup.oui-file")
		url := viper.GetString("lookup.oui-url")
		if cmd.Flags().Changed("oui-file") {
			var err error
			path, err = cmd.Flags().GetString("oui-file")
			if err != nil {
				return err
			}
		}
		if cmd.Flags().Changed("oui-url") {
			var err error
			url, err = cmd.Flags().GetString("oui-url")
			if err != nil {
				return err
			}
		}
		if err := oui.RefreshDatabaseWithProgress(cmd.Context(), path, url, cmd.ErrOrStderr()); err != nil {
			return err
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "OUI database updated: %s\n", path)
		return err
	},
}

func init() {
	rootCmd.AddCommand(updateDBCmd)
	updateDBCmd.Flags().StringP("oui-file", "O", "", "override the configured database path")
	updateDBCmd.Flags().String("oui-url", "", "override the configured database URL")
}

func warnDatabaseAge(out io.Writer, file *os.File) error {
	days, err := strconv.Atoi(fmt.Sprint(viper.Get("lookup.reminder-days")))
	if err != nil || days < 0 {
		return fmt.Errorf("lookup.reminder-days must be a non-negative integer")
	}
	if days == 0 {
		return nil
	}
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("check OUI database age: %w", err)
	}
	age := time.Since(info.ModTime())
	if age.Hours()/24 >= float64(days) {
		_, err = fmt.Fprintf(out, "Warning: OUI database is at least %d days old; run 'mactool updatedb' (with --oui-file if needed) to refresh it.\n", days)
		return err
	}
	return nil
}
