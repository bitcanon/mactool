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
	"fmt"
	"io"
)

type downloadProgress struct {
	destination io.Writer
	output      io.Writer
	total       int64
	written     int64
	lastPercent int
}

func (p *downloadProgress) Write(data []byte) (int, error) {
	n, err := p.destination.Write(data)
	p.written += int64(n)
	if err != nil {
		return n, err
	}
	if n != len(data) {
		return n, io.ErrShortWrite
	}
	if err := p.report(); err != nil {
		return n, fmt.Errorf("write download progress: %w", err)
	}
	return n, nil
}

func (p *downloadProgress) report() error {
	if p.total > 0 {
		percent := int(float64(p.written) * 100 / float64(p.total))
		if percent == p.lastPercent {
			return nil
		}
		if _, err := fmt.Fprintf(p.output, "\rDownload Progress: %d%%", percent); err != nil {
			return err
		}
		p.lastPercent = percent
		return nil
	}
	_, err := fmt.Fprintf(p.output, "\rDownload Progress: %d bytes", p.written)
	return err
}
