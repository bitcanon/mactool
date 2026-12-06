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
package script

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const fakeGit = `#!/bin/bash
set -euo pipefail
printf 'git' >> "$TRACE"; printf ' <%s>' "$@" >> "$TRACE"; printf '\n' >> "$TRACE"
case "$1" in
  status) printf '%s' "${MOCK_STATUS:-}" ;;
  symbolic-ref) echo main ;;
  config)
    if [[ "${MOCK_NO_UPSTREAM:-}" == 1 ]]; then exit 1; fi
    case "$3" in
      branch.main.remote) echo origin ;;
      branch.main.merge) echo refs/heads/main ;;
      *) exit 1 ;;
    esac ;;
  remote) echo 'https://github.com/bitcanon/mactool.git' ;;
  ls-remote)
    if [[ "$2" == "--tags" ]]; then
      printf '%s' "${MOCK_REMOTE_TAG:-}"
    else
      printf '%s\trefs/heads/main\n' "${MOCK_REMOTE_HEAD:-abc123}"
    fi ;;
  rev-parse) echo abc123 ;;
  show-ref) [[ "${MOCK_LOCAL_TAG:-}" == 1 ]] ;;
  tag|push) ;;
  *) exit 1 ;;
esac
`

const fakeGH = `#!/bin/bash
set -euo pipefail
printf 'gh' >> "$TRACE"; printf ' <%s>' "$@" >> "$TRACE"; printf '\n' >> "$TRACE"
if [[ "$1" == repo ]]; then
  echo 'https://github.com/bitcanon/mactool'
elif [[ "$1" == release && "$2" == create ]]; then
  if [[ "${MOCK_GH_FAILURE:-}" == 1 ]]; then exit 1; fi
  for arg in "$@"; do
    case "$arg" in
      *.zip|*.tgz) cp "$arg" "$CAPTURE/" ;;
    esac
  done
else
  exit 1
fi
`

const fakeGo = `#!/bin/bash
set -euo pipefail
printf 'go' >> "$TRACE"; printf ' <%s>' "$@" >> "$TRACE"; printf '\n' >> "$TRACE"
if [[ "$1" == test ]]; then
  [[ "$2" == ./... ]]
  exit
fi
[[ "$1" == build && "$CGO_ENABLED" == 0 ]]
if [[ "${MOCK_BUILD_FAIL:-}" == "$GOOS/$GOARCH" ]]; then exit 1; fi
shift
output=""
ldflags=""
while (($#)); do
  case "$1" in
    -o) output="$2"; shift 2 ;;
    -ldflags) ldflags="$2"; shift 2 ;;
    *) shift ;;
  esac
done
[[ "$ldflags" == "-s -w -X github.com/bitcanon/mactool/cmd.buildVersion=v1.3.0" ]]
printf 'target=%s/%s version=v1.3.0\n' "$GOOS" "$GOARCH" > "$output"
`

type releaseFixture struct {
	script, project, trace, capture, temp, tools string
}

func newReleaseFixture(t *testing.T, version string) releaseFixture {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("release script requires a Unix shell")
	}
	for _, tool := range []string{"bash", "tar", "zip"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is unavailable: %v", tool, err)
		}
	}
	dir := t.TempDir()
	f := releaseFixture{
		project: filepath.Join(dir, "project with spaces"),
		tools:   filepath.Join(dir, "mock tools"),
		capture: filepath.Join(dir, "captured archives"),
		temp:    filepath.Join(dir, "temporary files"),
		trace:   filepath.Join(dir, "trace"),
	}
	f.script = filepath.Join(f.project, "script", "release")
	for _, path := range []string{filepath.Dir(f.script), f.tools, f.capture, f.temp} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	source, err := os.ReadFile("release")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.script, source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.project, "version"), []byte(version), 0600); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"git": fakeGit, "gh": fakeGH, "go": fakeGo} {
		if err := os.WriteFile(filepath.Join(f.tools, name), []byte(content), 0755); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f releaseFixture) run(t *testing.T, extra ...string) (string, error) {
	t.Helper()
	command := exec.Command("bash", f.script)
	command.Env = append(os.Environ(),
		"PATH="+f.tools+string(os.PathListSeparator)+os.Getenv("PATH"),
		"TRACE="+f.trace, "CAPTURE="+f.capture, "TMPDIR="+f.temp)
	command.Env = append(command.Env, extra...)
	output, err := command.CombinedOutput()
	return string(output), err
}

func TestReleaseBuildsAndPublishesArchives(t *testing.T) {
	for _, version := range []string{"1.3.0\n", "v1.3.0\n"} {
		t.Run(strings.TrimSpace(version), func(t *testing.T) {
			f := newReleaseFixture(t, version)
			output, err := f.run(t)
			if err != nil {
				t.Fatalf("release failed: %v\n%s", err, output)
			}
			trace, err := os.ReadFile(f.trace)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{
				"go <test> <./...>",
				"git <tag> <-a> <v1.3.0> <-m> <Release v1.3.0>",
				"git <push> <origin> <refs/tags/v1.3.0:refs/tags/v1.3.0>",
				"gh <release> <create> <v1.3.0>",
			} {
				if !strings.Contains(string(trace), want) {
					t.Errorf("missing %q in trace:\n%s", want, trace)
				}
			}
			if strings.Count(string(trace), "git <push>") != 1 || !strings.Contains(string(trace), "<--verify-tag>") {
				t.Fatalf("unexpected push or release arguments:\n%s", trace)
			}
			archives, err := os.ReadDir(f.capture)
			if err != nil || len(archives) != 11 {
				t.Fatalf("archives = %v, error %v", archives, err)
			}
			for _, arch := range []string{"amd64", "386", "arm64"} {
				for _, system := range []string{"darwin", "linux", "windows", "freebsd"} {
					if system == "darwin" && arch == "386" {
						continue
					}
					extension, binary := ".tgz", "mactool"
					if system == "windows" {
						extension, binary = ".zip", "mactool.exe"
					}
					path := filepath.Join(f.capture, fmt.Sprintf("mactool-%s-%s-1.3.0%s", system, arch, extension))
					name, content := readArchive(t, path)
					if name != binary || content != fmt.Sprintf("target=%s/%s version=v1.3.0\n", system, arch) {
						t.Errorf("%s contains %q %q", path, name, content)
					}
				}
			}
			remaining, err := os.ReadDir(f.temp)
			if err != nil || len(remaining) != 0 {
				t.Fatalf("temporary files remain: %v, error %v", remaining, err)
			}
		})
	}
}

func readArchive(t *testing.T, path string) (string, string) {
	t.Helper()
	if strings.HasSuffix(path, ".zip") {
		archive, err := zip.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		defer archive.Close()
		if len(archive.File) != 1 {
			t.Fatalf("%s contains %d files", path, len(archive.File))
		}
		reader, err := archive.File[0].Open()
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		return archive.File[0].Name, string(data)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	zipped, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer zipped.Close()
	reader := tar.NewReader(zipped)
	header, err := reader.Next()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reader.Next(); err != io.EOF {
		t.Fatalf("%s contains extra files: %v", path, err)
	}
	return header.Name, string(data)
}

func TestReleasePreflightAndFailure(t *testing.T) {
	for _, tt := range []struct {
		name, version, env, message string
	}{
		{"empty version", "", "", "Invalid version"},
		{"invalid version", "1.3.0/unsafe", "", "Invalid version"},
		{"dirty worktree", "1.3.0", "MOCK_STATUS= M file", "Working tree must be clean"},
		{"missing upstream", "1.3.0", "MOCK_NO_UPSTREAM=1", "Release requires a remote tracking branch"},
		{"remote mismatch", "1.3.0", "MOCK_REMOTE_HEAD=other", "Local HEAD must match"},
		{"local tag", "1.3.0", "MOCK_LOCAL_TAG=1", "Local tag v1.3.0 already exists"},
		{"remote tag", "1.3.0", "MOCK_REMOTE_TAG=existing", "Remote tag v1.3.0 already exists"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newReleaseFixture(t, tt.version)
			extra := []string{}
			if tt.env != "" {
				extra = append(extra, tt.env)
			}
			output, err := f.run(t, extra...)
			if err == nil || !strings.Contains(output, tt.message) {
				t.Fatalf("output = %q, error %v", output, err)
			}
			trace, err := os.ReadFile(f.trace)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if strings.Contains(string(trace), "go <build>") || strings.Contains(string(trace), "git <push>") {
				t.Fatalf("preflight executed build or push: %s", trace)
			}
		})
	}
	t.Run("failed build cleans temporary files", func(t *testing.T) {
		f := newReleaseFixture(t, "1.3.0")
		output, err := f.run(t, "MOCK_BUILD_FAIL=linux/amd64")
		if err == nil {
			t.Fatalf("expected build failure: %s", output)
		}
		remaining, err := os.ReadDir(f.temp)
		if err != nil || len(remaining) != 0 {
			t.Fatalf("temporary files remain: %v, error %v", remaining, err)
		}
		trace, err := os.ReadFile(f.trace)
		if err != nil || strings.Contains(string(trace), "git <push>") {
			t.Fatalf("unexpected push: %s, error %v", trace, err)
		}
	})
	t.Run("failed publish retains archives", func(t *testing.T) {
		f := newReleaseFixture(t, "1.3.0")
		output, err := f.run(t, "MOCK_GH_FAILURE=1")
		if err == nil || !strings.Contains(output, "assets remain in") {
			t.Fatalf("output = %q, error %v", output, err)
		}
		dirs, err := os.ReadDir(f.temp)
		if err != nil || len(dirs) != 1 || !dirs[0].IsDir() {
			t.Fatalf("retained release directory = %v, error %v", dirs, err)
		}
		assets, err := os.ReadDir(filepath.Join(f.temp, dirs[0].Name()))
		if err != nil || len(assets) != 11 {
			t.Fatalf("retained assets = %v, error %v", assets, err)
		}
	})
}
