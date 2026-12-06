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
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/bitcanon/mactool/debug"
	"github.com/bitcanon/mactool/mac"
	"github.com/bitcanon/mactool/oui"
	"github.com/bitcanon/mactool/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const defaultGenerateCount = 100

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate random MAC addresses",
	Long: `Generate random 48-bit unicast MAC addresses, unique within this invocation.
Without a vendor, addresses are locally administered. With --vendor, select
randomly from matching organization OUIs in the local database.
Addresses may collide with real devices or addresses from other invocations.`,
	Example: `  mactool generate
  mactool generate --count 10 --vendor Cisco
  mactool generate -n 10 -u -d . -g 4`,
	Args:         cobra.NoArgs,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		count, err := strconv.Atoi(fmt.Sprint(viper.Get("generate.count")))
		if err != nil || count < 1 || count > mac.MaxGenerateCount {
			return fmt.Errorf("count must be between 1 and %d", mac.MaxGenerateCount)
		}
		delimiter := viper.GetString("generate.delimiter")
		if delimiter != "=" && delimiter != ":" && delimiter != "-" && delimiter != "." && delimiter != "" {
			return fmt.Errorf("invalid delimiter %q: use =, :, -, ., or an empty string", delimiter)
		}
		groupSize, err := strconv.Atoi(fmt.Sprint(viper.Get("generate.group-size")))
		if err != nil || groupSize != 0 && groupSize != 2 && groupSize != 4 && groupSize != 6 {
			return fmt.Errorf("group size must be 0, 2, 4, or 6")
		}
		format := createMacFormatFromFlags(viper.GetBool("generate.upper"), viper.GetBool("generate.lower"), delimiter, groupSize)

		vendor := viper.GetString("generate.vendor")
		var prefixes []string
		if vendor != "" || cmd.Flags().Changed("vendor") {
			if strings.TrimSpace(vendor) == "" {
				return fmt.Errorf("vendor must not be empty")
			}
			path := viper.GetString("generate.oui-file")
			if path == "" {
				path = viper.GetString("lookup.oui-file")
			}
			prefixes, err = vendorPrefixes(cmd.ErrOrStderr(), path, strings.TrimSpace(vendor))
			if err != nil {
				return err
			}
		}
		addresses, err := mac.GenerateMacAddresses(count, prefixes)
		if err != nil {
			return err
		}

		var out io.Writer = cmd.OutOrStdout()
		var file *os.File
		if filename := viper.GetString("generate.output-file"); filename != "" {
			file, err = utils.GetOutputStream(filename, viper.GetBool("generate.append"))
			if err != nil {
				return err
			}
			out = file
		}
		if viper.GetBool("debug") {
			debug.PrintConfigDebug()
		}
		err = writeGeneratedAddresses(out, addresses, format)
		if file != nil {
			err = errors.Join(err, file.Close())
		}
		return err
	},
}

func vendorPrefixes(warning io.Writer, path, vendor string) ([]string, error) {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("OUI database not found at %s; run 'mactool updatedb' or specify --oui-file", path)
	}
	if err != nil {
		return nil, fmt.Errorf("open OUI database: %w", err)
	}
	defer file.Close()
	if err := warnDatabaseAge(warning, file); err != nil {
		return nil, err
	}
	db, err := oui.LoadDatabase(file)
	if err != nil {
		return nil, fmt.Errorf("load OUI database: %w", err)
	}
	matches, err := db.FindAllVendors(vendor, oui.FilterOptions{Organization: true})
	if err != nil {
		return nil, err
	}
	var prefixes []string
	for _, entry := range matches.Entries {
		if entry.Assignment == "Assignment" && entry.Organization == "Organization Name" {
			continue
		}
		prefixes = append(prefixes, entry.Assignment)
	}
	if len(prefixes) == 0 {
		return nil, fmt.Errorf("no OUI found for vendor %q", vendor)
	}
	return prefixes, nil
}

func writeGeneratedAddresses(out io.Writer, addresses []string, format mac.MacFormat) error {
	for _, address := range addresses {
		formatted, err := mac.FormatMacAddress(address, format)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(out, formatted); err != nil {
			return err
		}
	}
	return nil
}

func init() {
	rootCmd.AddCommand(generateCmd)
	flags := generateCmd.Flags()
	flags.IntP("count", "n", defaultGenerateCount, "number of unique addresses to generate (1-100000)")
	flags.String("vendor", "", "match vendor organization name (case-insensitive substring)")
	flags.StringP("oui-file", "O", "", "OUI CSV file (defaults to lookup.oui-file)")
	flags.BoolP("upper", "u", false, "convert MAC addresses to upper case")
	flags.BoolP("lower", "l", false, "convert MAC addresses to lower case")
	flags.StringP("delimiter", "d", "=", "delimiter between hex groups (default preserves colons)")
	flags.IntP("group-size", "g", 0, "number of characters in each hex group (default 2)")
	flags.StringP("output-file", "o", "", "write output to file")
	flags.BoolP("append", "a", false, "append when writing to file with --output-file")
	for _, name := range []string{"count", "vendor", "oui-file", "upper", "lower", "delimiter", "group-size", "output-file", "append"} {
		viper.BindPFlag("generate."+name, flags.Lookup(name))
	}
}
