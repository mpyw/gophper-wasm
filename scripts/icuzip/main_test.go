package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// archive makes an ICU archive of pairs of a name and data.
func archive(files ...string) string {
	n := len(files) / 2
	toc := binary.LittleEndian.AppendUint32(nil, uint32(n))
	names, data := "", ""
	base := 4 + 8*n
	size := 0
	for i := 0; i < n; i++ {
		size += len(files[2*i]) + 1
	}
	for i := 0; i < n; i++ {
		toc = binary.LittleEndian.AppendUint32(toc, uint32(base+len(names)))
		toc = binary.LittleEndian.AppendUint32(toc, uint32(base+size+len(data)))
		names += files[2*i] + "\x00"
		data += files[2*i+1]
	}
	return "\x18\x00\xda\x27\x14\x00\x00\x00\x00\x00\x02\x00CmnD" + strings.Repeat("\x00", 8) + string(toc) + names + data
}

func TestConvert(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.dat"), filepath.Join(dir, "out.zip")
	if err := os.WriteFile(in, []byte(archive("icudt/b.res", "beta", "icudt/a/c.res", "")), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := convert(in, out); err != nil {
		t.Fatal(err)
	}
	zipped, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(zipped), int64(len(zipped)))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"icudt/b.res": "beta", "icudt/a/c.res": ""} {
		if got, err := fs.ReadFile(z, name); string(got) != want || err != nil {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	if err := convert(filepath.Join(dir, "none"), out); err == nil {
		t.Error("no error without a file")
	}
}

func TestParseMalformed(t *testing.T) {
	good := archive("a", "x")
	for name, data := range map[string]string{
		"empty": "", "another format": "\x18\x00\xda\x27" + strings.Repeat("x", 30), "cut": good[:26],
		"a count past the end": good[:24] + "\xff\xff\x00\x00" + good[28:],
		"a name past the end":  good[:28] + "\xff\xff\x00\x00" + good[32:],
		"data past the end":    good[:32] + "\xff\xff\x00\x00" + good[36:],
		"a path outside":       archive("../a", "x"),
	} {
		if _, err := parse(data); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
