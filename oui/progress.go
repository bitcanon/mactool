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
