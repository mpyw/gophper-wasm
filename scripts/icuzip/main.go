// Command icuzip turns ICU's data archive, icudt*.dat, into a zip file.
//
// ICU's own form is not compressed, and a Go module may hold 500 MiB of
// files, uncompressed. Package icudata reads the result.
//
// Usage: icuzip IN.dat OUT.zip
package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: icuzip IN.dat OUT.zip")
		os.Exit(2)
	}
	if err := convert(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "icuzip:", err)
		os.Exit(1)
	}
}

func convert(in, out string) error {
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	files, err := parse(string(data))
	if err != nil {
		return fmt.Errorf("%s: %w", in, err)
	}
	zipped, err := pack(files)
	if err != nil {
		return err
	}
	return os.WriteFile(out, zipped, 0o644)
}

type file struct{ name, data string }

var errFormat = errors.New("not an ICU data archive")

// parse reads the table of contents: after a header, whose length comes
// first, a count, and the offsets of a name and of the data for each file.
// The files are in the order of their data.
func parse(data string) ([]file, error) {
	if len(data) < 24 || data[2:4] != "\xda\x27" || data[12:16] != "CmnD" {
		return nil, errFormat
	}
	header := int(binary.LittleEndian.Uint16([]byte(data[:2])))
	if len(data) < header+4 {
		return nil, errFormat
	}
	data = data[header:]
	u32 := func(at int) int { return int(binary.LittleEndian.Uint32([]byte(data[at : at+4]))) }
	n, end := u32(0), len(data)
	if n > (len(data)-4)/8 {
		return nil, errFormat
	}
	files := make([]file, n)
	for i := n - 1; i >= 0; i-- {
		at, from := u32(4+8*i), u32(8+8*i)
		if at > len(data) || from > end {
			return nil, errFormat
		}
		name, _, ok := strings.Cut(data[at:], "\x00")
		if !ok || !fs.ValidPath(name) {
			return nil, errFormat
		}
		files[i], end = file{name, data[from:end]}, from
	}
	return files, nil
}

// pack writes the same bytes for the same files.
func pack(files []file) ([]byte, error) {
	files = slices.SortedFunc(slices.Values(files), func(a, b file) int { return strings.Compare(a.name, b.name) })
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	z.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) { return flate.NewWriter(w, flate.BestCompression) })
	for _, f := range files {
		w, err := z.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Deflate})
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(w, f.data); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
