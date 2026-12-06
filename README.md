# MAC Tool

## Overview

MAC Tool is a command-line utility designed to simplify common tasks related to MAC addresses in network, security, and data scenarios. Whether you need to extract MAC addresses from text, format them differently, or look up their vendors, MAC Tool has got you covered.

![mactool-extract-demo1](docs/img/mactool-demo.gif)

MAC Tool offers versatile functionality:

- **Extraction**: You can input text directly, pipe it, or read from a file into MAC Tool, and it will efficiently extract MAC addresses from the provided content.
- **Formatting**: MAC Tool enables you to transform MAC addresses with ease. You have the flexibility to change the formatting, including altering the separator character to colons (`:`), hyphens (`-`) and periods (`.`), catering to your specific needs.
- **Generation**: Generate random MAC addresses, optionally using a vendor's OUI.
- **Redaction**: Hide all or part of MAC addresses in text before sharing it.
- **Vendor Lookup**: Additionally, MAC Tool empowers you to quickly retrieve vendor information associated with MAC addresses, simplifying network management and analysis tasks.

## Usage

```bash
mactool [command]
```

## Available Commands

- `extract`: Extract MAC addresses from the input string
- `config init`: Create an editable configuration file
- `format`: Change format of MAC addresses from the input string
- `generate`: Generate random MAC addresses
- `info`: Print configuration and database information
- `lookup`: Lookup vendors of MAC addresses from the input string
- `redact`: Redact MAC addresses in text
- `updatedb`: Download the latest OUI database

## Flags

- `--config string` : Config file (default is $HOME/.mactool.yaml)
- `-h, --help` : Help for mactool
- `-v, --version` : Version for mactool

Use `mactool [command] --help` for more information about a specific command.

## Installation

Here's a short instruction on how to get started using the MAC Tool application by downloading the executable from its GitHub releases page and placing the file in your PATH:

1. **Download the Executable**:

   Visit the MAC Tool releases page on GitHub by following this link: [https://github.com/bitcanon/mactool/releases](https://github.com/bitcanon/mactool/releases).

2. **Choose Your Operating System**:

   On the releases page, you will find a list of available releases for various operating systems. Choose the appropriate release for your system. MAC Tool supports most operating systems, so select the one that matches your setup, such as Windows, macOS, or Linux.

3. **Download and Extract the Executable**:

   When you click on the release version to download, you will typically receive a compressed archive file (e.g., a `.zip` or `.tgz` file) that contains the MAC Tool executable. Download this compressed archive and extract the executable from it using your preferred archive utility.

4. **Place the Executable in Your PATH**:

   Once the executable is downloaded and extracted, move it to a directory that is included in your systems PATH. This ensures that you can run the `mactool` command from any location in your terminal.

5. **Verify Installation**:

   To verify that the installation was successful, open a terminal window and type:

   ```bash
   mactool --version
   ```
   If you see the version number of MAC Tool displayed in the terminal, it means the tool is installed and ready to use.

With these steps, you should now have the MAC Tool executable properly downloaded, extracted, and accessible from your terminal. Enjoy using MAC Tool for your MAC address-related tasks!

## Getting Started

Let's explore some of the common use cases for MAC Tool.

### Extract MAC Addresses

To extract MAC addresses from a text string, use the `extract` command. For example:

```bash
mactool extract "Here are some MAC addresses: 00:1A:2B:3C:4D:5E, 11-22-33-44-55-66"
```

This command will extract and display the MAC addresses found in the input string:
    
```bash
00:1A:2B:3C:4D:5E
11-22-33-44-55-66
```

Use the `extract` command in interactive mode to extract MAC addresses from a text pasted into the terminal:

![mactool-extract-demo1](docs/img/mactool-extract-demo1.gif)

For more details on the `extract` command, please refer to [Extract Command](https://github.com/bitcanon/mactool/wiki/Extract-Command) documentation.

### Format MAC Addresses

You can change the format of MAC addresses using the `format` command. For instance:

```bash
mactool format "00:1A:2B:3C:4D:5E" --delimiter="-" --lower
```

This will format the MAC address with hyphens instead of colons and in lowercase:
```bash
00-1a-2b-3c-4d-5e
```

Use the `format` command in interactive mode to format MAC addresses from a text pasted into the terminal:

![mactool-format-demo1](docs/img/mactool-format-demo1.gif)

For more details on the `format` command, please refer to [Format Command](https://github.com/bitcanon/mactool/wiki/Format-Command) documentation.

### Generate MAC Addresses

`mactool generate` produces 100 locally administered unicast MAC addresses by
default. Set the number with `--count` (`-n`), from 1 to 100,000, or configure
`generate.count` in the YAML file.

```bash
mactool generate -n 10
mactool generate -n 10 --vendor Cisco
mactool generate -n 10 --upper --delimiter . --group-size 4
```

`--vendor` matches organization names case-insensitively by substring, and
randomly selects from all matching OUIs. It uses `lookup.oui-file` or an
override supplied with `--oui-file` (`-O`); run `mactool updatedb` if the
database is missing. Without `--vendor`, no database is needed. The formatting
flags match `format` and default to lowercase colon-separated addresses.

Addresses are unique within one invocation only. They are not guaranteed
unique across invocations or against real devices; vendor-based addresses use
globally assigned OUIs and can collide with real devices.

### Redact MAC Addresses

Redact all address digits by default, or select `--part oui` for the first
24 bits or `--part uid` for the remaining bits:

```bash
mactool redact --part uid "device 00:1A:2B:3C:4D:5E"
# device 00:1A:2B:**:**:**
mactool redact --mask-char X "001a.ca13.bb23"
# xxxx.xxxx.xxxx
mactool redact --randomize --part uid "00:1A:2B:3C:4D:5E"
mactool redact -m X -p uid "001a.ca13.bb23"
mactool redact -r -p uid "00:1A:2B:3C:4D:5E"
cat input.txt | mactool redact > redacted.txt
mactool redact -i input.txt -o redacted.txt
```

The default mask is `*`. A custom single printable letter is lowercase for
lowercase addresses and uppercase for uppercase, mixed-case, or numeric-only
addresses. `--randomize` instead replaces the selected digits
with random hexadecimal digits, independently for each occurrence; repeated
addresses will not necessarily remain linked. Randomized values are not
guaranteed to be valid or unique MAC addresses.

Redaction preserves separators and surrounding text. It recognizes the grouped
48-bit and 64-bit formats supported by `extract`, as well as unseparated
12- and 16-digit hexadecimal addresses. Unseparated hexadecimal identifiers
can also be matched. Valid IPv6 addresses are preserved where recognized.
Because colon-separated eight-octet EUI-64 addresses are also valid IPv6, they
are preserved rather than redacted. Review the output before sharing:
unsupported address formats, ambiguous addresses and other sensitive
information may not be redacted.

### Information

To get information about the configuration and database, use the `info` command. For example:

```bash
mactool info
```

This will provide you with information about the configuration variables and database information.

For more details on the `info` command, please refer to [Info Command](https://github.com/bitcanon/mactool/wiki/Info-Command) documentation.

### Lookup Vendors

To lookup vendors of MAC addresses, utilize the `lookup` command. Here's an example:

```bash
mactool lookup "Let's lookup some MACs 00:1A:2B:3C:4D:5E, 00-11-22-33-44-55, and so on..."
```

This will provide you with information about the vendor associated with the given MAC address:
```bash
00:1A:2B:3C:4D:5E (Ayecom Technology Co., Ltd.)
00-11-22-33-44-55 (CIMSYS Inc)
```

Use the `lookup` command in interactive mode to lookup MAC addresses vendors from a text pasted into the terminal:

![mactool-lookup-demo1](docs/img/mactool-lookup-demo1.gif)

For more details on the `lookup` command, please refer to [Lookup Command](https://github.com/bitcanon/mactool/wiki/Lookup-Command) documentation.

### Update the OUI Database

Run `mactool updatedb` to download the IEEE MA-L database. The download is
validated before replacing the existing file; a failed update leaves it intact.
Download progress is shown on stderr as a percentage when the response size is
known, or as downloaded bytes otherwise.
The command uses the same `lookup.oui-file` and `lookup.oui-url` configuration
as `lookup`. Use `--oui-file` (`-O`) or `--oui-url` to override either for one
update.

Both `lookup` and `lookup vendor` warn on stderr when the local database file
is at least 30 days old. This is based on the file's modification time, not an
online check. Set `lookup.reminder-days` to another number of days, or `0` to
disable the reminder. For example, in `~/.mactool.yaml`:

```yaml
lookup:
  reminder-days: 30
```

The equivalent environment variable is `MACTOOL_LOOKUP_REMINDER_DAYS`.
Lookups do not automatically refresh an existing database.

## Configuration

You can customize MAC Tool's behavior by using a configuration file. By default, the tool looks for a configuration file at `$HOME/.mactool.yaml`.

Create an editable file containing the default settings with:

```bash
mactool config init
mactool --config ./mactool.yaml config init
```

Existing files are protected; use `mactool config init --force` to replace one.
Non-regular files, including symlinks, are not replaced even with `--force`.
The custom path must end in `.yaml` or `.yml`. Command-line flags and
environment variables take precedence over settings in the file.
If another default configuration exists (for example `~/.mactool.yml`), use
`--config` to choose a destination explicitly.

## Releasing

Set the root `version` file to the release version (with or without a `v`
prefix), commit the changes, and push the branch. Run `script/release` from a
clean working tree with Go, Git, GitHub CLI, tar, and zip installed. The
tracking branch must point to `bitcanon/mactool` and match local HEAD.

The script tests all packages, builds release archives, creates and pushes only
the new annotated tag, then publishes the GitHub release. Release binaries
report the tag via `--version`. If tagging or publishing fails, the script
retains the archives and prints their location; check the local and remote tag
before retrying or publishing manually.

## License

MAC Tool is open-source software licensed under the [MIT License](LICENSE).