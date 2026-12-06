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
	"os"
	"strings"

	"github.com/bitcanon/mactool/cli"
	"github.com/bitcanon/mactool/debug"
	"github.com/bitcanon/mactool/mac"
	"github.com/bitcanon/mactool/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var redactCmd = &cobra.Command{
	Use:   "redact [input]",
	Short: "Redact MAC addresses in text",
	Long: `Replace MAC address digits with * by default, or randomize them,
while preserving separators and surrounding text.
Use --part to redact the entire address (default), its first 24 bits (oui),
or the remaining bits (uid). Input can be arguments, stdin, or a file.
Valid IPv6 addresses are preserved, including ambiguous colon-separated EUI-64s.
Review the output before sharing; only recognized MAC formats are redacted.`,
	Example: `  mactool redact "device 00:1A:2B:3C:4D:5E"
  mactool redact --part uid "device 00:1A:2B:3C:4D:5E"
  mactool redact --randomize "device 00:1A:2B:3C:4D:5E"
  mactool redact --mask-char X "device 00:1A:2B:3C:4D:5E"
  mactool redact -i input.txt -o redacted.txt
  cat input.txt | mactool redact --part oui`,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		part := viper.GetString("redact.part")
		var input string
		var err error
		if filename := viper.GetString("redact.input-file"); filename != "" {
			var data []byte
			data, err = os.ReadFile(filename)
			input = string(data)
		} else if len(args) > 0 {
			input = strings.Join(args, " ") + "\n"
		} else {
			var stat os.FileInfo
			stat, err = os.Stdin.Stat()
			if err == nil {
				if stat.Mode()&os.ModeCharDevice == 0 {
					input, err = cli.ProcessStdin()
				} else {
					input, err = cli.ProcessInteractiveInput()
					if input != "" {
						input += "\n"
					}
				}
			}
		}
		if err != nil {
			return err
		}

		randomize := viper.GetBool("redact.randomize")
		mask := []rune(viper.GetString("redact.mask-char"))
		if !randomize && len(mask) != 1 {
			return fmt.Errorf("mask character must be a single printable character")
		}
		var maskChar rune
		if len(mask) == 1 {
			maskChar = mask[0]
		}
		output, err := mac.RedactMacAddressesWithOptions(input, mac.RedactOptions{
			Part: part, MaskChar: maskChar, Randomize: randomize,
		})
		if err != nil {
			return err
		}
		filename := viper.GetString("redact.output-file")
		out, err := utils.GetOutputStream(filename, viper.GetBool("redact.append"))
		if err != nil {
			return err
		}
		if viper.GetBool("debug") {
			debug.PrintConfigDebug()
		}
		_, writeErr := fmt.Fprint(out, output)
		if filename != "" {
			closeErr := out.Close()
			if writeErr == nil {
				writeErr = closeErr
			}
		}
		return writeErr
	},
}

func init() {
	rootCmd.AddCommand(redactCmd)
	redactCmd.Flags().StringP("part", "p", "all", "portion to redact: all, oui, or uid")
	redactCmd.Flags().BoolP("randomize", "r", false, "replace the selected portion with random hexadecimal digits")
	redactCmd.Flags().StringP("mask-char", "m", "*", "single character used for masking (ignored with --randomize)")
	redactCmd.Flags().StringP("input-file", "i", "", "read input from file")
	redactCmd.Flags().StringP("output-file", "o", "", "write output to file")
	redactCmd.Flags().BoolP("append", "a", false, "append when writing to file with --output-file")
	viper.BindPFlag("redact.part", redactCmd.Flags().Lookup("part"))
	viper.BindPFlag("redact.randomize", redactCmd.Flags().Lookup("randomize"))
	viper.BindPFlag("redact.mask-char", redactCmd.Flags().Lookup("mask-char"))
	viper.BindPFlag("redact.input-file", redactCmd.Flags().Lookup("input-file"))
	viper.BindPFlag("redact.output-file", redactCmd.Flags().Lookup("output-file"))
	viper.BindPFlag("redact.append", redactCmd.Flags().Lookup("append"))
}
