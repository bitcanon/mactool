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
package oui

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// RefreshDatabase downloads and validates the IEEE MA-L CSV before replacing the
// destination. A failed update leaves an existing database untouched.
func RefreshDatabase(ctx context.Context, path, url string) error {
	return RefreshDatabaseWithProgress(ctx, path, url, nil)
}

// RefreshDatabaseWithProgress reports download progress to the supplied writer.
// When the response length is unknown, it reports bytes instead of a percentage.
func RefreshDatabaseWithProgress(ctx context.Context, path, url string, progress io.Writer) error {
	info, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect database: %w", err)
	}
	mode := os.FileMode(0644)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			path, err = filepath.EvalSymlinks(path)
			if err != nil {
				return fmt.Errorf("resolve database symlink: %w", err)
			}
			info, err = os.Stat(path)
			if err != nil {
				return fmt.Errorf("inspect database: %w", err)
			}
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("database path is not a regular file: %s", path)
		}
		mode = info.Mode().Perm()
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".oui-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary database: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	if err := downloadDatabase(ctx, file, url, progress); err != nil {
		return fmt.Errorf("download database: %w", err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("rewind database: %w", err)
	}
	if err := validateDatabase(file); err != nil {
		return fmt.Errorf("invalid database: %w", err)
	}
	if err := file.Chmod(mode); err != nil {
		return fmt.Errorf("set database permissions: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync database: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace database: %w", err)
	}
	return nil
}

func validateDatabase(r io.Reader) error {
	reader := csv.NewReader(r)
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("read header: %w", err)
	}
	expected := []string{"Registry", "Assignment", "Organization Name", "Organization Address"}
	if len(header) != len(expected) {
		return fmt.Errorf("expected IEEE MA-L CSV header")
	}
	for i := range expected {
		if header[i] != expected[i] {
			return fmt.Errorf("expected IEEE MA-L CSV header")
		}
	}
	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read row %d: %w", count+2, err)
		}
		assignment := record[1]
		if record[0] != "MA-L" || len(assignment) != 6 || strings.TrimSpace(record[2]) == "" {
			return fmt.Errorf("invalid MA-L row %d", count+2)
		}
		for _, c := range assignment {
			if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'F') {
				return fmt.Errorf("invalid assignment on row %d", count+2)
			}
		}
		count++
	}
	if count == 0 {
		return fmt.Errorf("database contains no assignments")
	}
	return nil
}
