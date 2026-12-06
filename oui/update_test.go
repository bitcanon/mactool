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
package oui_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bitcanon/mactool/oui"
	"github.com/spf13/viper"
)

const validDatabase = "Registry,Assignment,Organization Name,Organization Address\nMA-L,001122,Example,Somewhere\n"

func TestRefreshDatabase(t *testing.T) {
	tests := []struct {
		name, body string
		status     int
		wantError  bool
	}{
		{"valid", validDatabase, http.StatusOK, false},
		{"http failure", validDatabase, http.StatusInternalServerError, true},
		{"empty", "", http.StatusOK, true},
		{"html", "<html>error</html>", http.StatusOK, true},
		{"header only", "Registry,Assignment,Organization Name,Organization Address\n", http.StatusOK, true},
		{"short row", "Registry,Assignment,Organization Name,Organization Address\nMA-L,001122\n", http.StatusOK, true},
		{"invalid assignment", "Registry,Assignment,Organization Name,Organization Address\nMA-L,NOPE12,Example,Somewhere\n", http.StatusOK, true},
		{"malformed csv", validDatabase + "MA-L,334455,\"bad", http.StatusOK, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.UserAgent() != "mactool" {
					t.Errorf("user agent = %q", r.UserAgent())
				}
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()
			dir := t.TempDir()
			path := filepath.Join(dir, "oui.csv")
			if err := os.WriteFile(path, []byte("old database"), 0600); err != nil {
				t.Fatal(err)
			}
			err := oui.RefreshDatabase(context.Background(), path, server.URL)
			if (err != nil) != tt.wantError {
				t.Fatalf("update error = %v, want error %v", err, tt.wantError)
			}
			want := validDatabase
			if tt.wantError {
				want = "old database"
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != want {
				t.Fatalf("database = %q, error %v", data, err)
			}
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatalf("database mode = %v, error %v", info, err)
			}
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 1 {
				t.Fatalf("temporary files remain: %v, error %v", files, err)
			}
		})
	}
}

func TestRefreshDatabaseNewAndCancelled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, validDatabase)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "oui.csv")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := oui.RefreshDatabase(ctx, path, server.URL); err == nil {
		t.Fatal("expected cancelled download error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("cancelled download created database: %v", err)
	}
	if err := oui.RefreshDatabase(context.Background(), path, server.URL); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != validDatabase {
		t.Fatalf("new database = %q, error %v", data, err)
	}
	db, err := oui.LoadDatabase(strings.NewReader(string(data)))
	if err != nil || db.FindOuiByAssignment("001122") == nil {
		t.Fatalf("downloaded database cannot be used for lookup: %v", err)
	}
}

func TestRefreshDatabaseTruncatedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		fmt.Fprint(w, validDatabase)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "oui.csv")
	if err := os.WriteFile(path, []byte("old database"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := oui.RefreshDatabase(context.Background(), path, server.URL); err == nil {
		t.Fatal("expected truncated response error")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "old database" {
		t.Fatalf("database = %q, error %v", data, err)
	}
}

type progressChannel chan string

func (c progressChannel) Write(p []byte) (int, error) {
	c <- string(p)
	return len(p), nil
}

func TestRefreshDatabaseReportsProgressDuringDownload(t *testing.T) {
	release := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(validDatabase)))
		mid := len(validDatabase) / 2
		io.WriteString(w, validDatabase[:mid])
		w.(http.Flusher).Flush()
		<-release
		io.WriteString(w, validDatabase[mid:])
	}))
	defer server.Close()
	defer close(release)
	progress := make(progressChannel, 10)
	result := make(chan error, 1)
	path := filepath.Join(t.TempDir(), "oui.csv")
	go func() {
		result <- oui.RefreshDatabaseWithProgress(context.Background(), path, server.URL, progress)
	}()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case message := <-progress:
			if strings.Contains(message, "49%") || strings.Contains(message, "50%") {
				release <- struct{}{}
				goto finished
			}
		case err := <-result:
			t.Fatalf("download finished before intermediate progress: %v", err)
		case <-deadline:
			t.Fatal("no intermediate progress while download was in flight")
		}
	}
finished:
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	close(progress)
	var remaining strings.Builder
	for message := range progress {
		remaining.WriteString(message)
	}
	if !strings.Contains(remaining.String(), "100%") {
		t.Fatalf("missing final percentage: %q", remaining.String())
	}
}

func TestRefreshDatabaseUnknownSizeProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		fmt.Fprint(w, validDatabase)
	}))
	defer server.Close()
	var progress bytes.Buffer
	if err := oui.RefreshDatabaseWithProgress(context.Background(), filepath.Join(t.TempDir(), "oui.csv"), server.URL, &progress); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(progress.String(), fmt.Sprintf("%d bytes", len(validDatabase))) || strings.Contains(progress.String(), "%") {
		t.Fatalf("unknown-length progress = %q", progress.String())
	}
}

type failingProgress struct{}

func (failingProgress) Write([]byte) (int, error) {
	return 0, errors.New("progress output failed")
}

func TestRefreshDatabaseProgressErrorPreservesDatabase(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, validDatabase)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "oui.csv")
	if err := os.WriteFile(path, []byte("old database"), 0600); err != nil {
		t.Fatal(err)
	}
	err := oui.RefreshDatabaseWithProgress(context.Background(), path, server.URL, failingProgress{})
	if err == nil || !strings.Contains(err.Error(), "progress output failed") {
		t.Fatalf("expected progress error, got %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "old database" {
		t.Fatalf("database = %q, error %v", data, err)
	}
}

func TestMissingDatabaseDownloadReportsProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, validDatabase)
	}))
	defer server.Close()
	viper.Set("lookup.oui-url", server.URL)
	t.Cleanup(func() { viper.Set("lookup.oui-url", nil) })
	input, inputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	output, outputWriter, err := os.Pipe()
	if err != nil {
		input.Close()
		inputWriter.Close()
		t.Fatal(err)
	}
	defer input.Close()
	defer output.Close()
	defer outputWriter.Close()
	if _, err := inputWriter.WriteString("\n"); err != nil {
		t.Fatal(err)
	}
	if err := inputWriter.Close(); err != nil {
		t.Fatal(err)
	}
	oldInput, oldStderr := os.Stdin, os.Stderr
	os.Stdin, os.Stderr = input, outputWriter
	t.Cleanup(func() { os.Stdin, os.Stderr = oldInput, oldStderr })
	path := filepath.Join(t.TempDir(), "oui.csv")
	err = oui.UpdateDatabase(path)
	outputWriter.Close()
	if err != nil {
		t.Fatal(err)
	}
	progress, err := io.ReadAll(output)
	if err != nil || !strings.Contains(string(progress), "100%") {
		t.Fatalf("progress = %q, error %v", progress, err)
	}
}

func TestRefreshDatabaseSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.csv")
	link := filepath.Join(dir, "link.csv")
	if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, validDatabase)
	}))
	defer server.Close()
	if err := oui.RefreshDatabase(context.Background(), link, server.URL); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(link)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink not preserved: %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != validDatabase {
		t.Fatalf("target = %q, error %v", data, err)
	}
}
