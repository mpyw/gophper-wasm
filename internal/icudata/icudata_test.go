package icudata

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// pack makes a zip file of pairs of a name and data.
func pack(t *testing.T, files ...string) string {
	t.Helper()
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for i := 0; i < len(files); i += 2 {
		w, err := z.Create(files[i])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, files[i+1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestFS(t *testing.T) {
	long := strings.Repeat("alpha", 1000)
	f := FS(pack(t, "icudt/a.res", long, "icudt/b/c.res", "", "icudt/d.res", "delta"))
	if err := fstest.TestFS(f, "icudt/a.res", "icudt/b/c.res", "icudt/d.res"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if got, err := fs.ReadFile(f, "icudt/a.res"); string(got) != long || err != nil {
			t.Errorf("%d bytes, %v", len(got), err)
		}
	}
	a, err := f.Open("icudt/d.res")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := a.(io.Seeker).Seek(-2, io.SeekEnd); n != 3 || err != nil {
		t.Errorf("seek: %d, %v", n, err)
	}
	if got, err := io.ReadAll(a); string(got) != "ta" || err != nil {
		t.Errorf("after a seek: %q, %v", got, err)
	}
}

func TestFSErrors(t *testing.T) {
	good := pack(t, "a", strings.Repeat("alpha", 1000))
	for name, f := range map[string]fs.FS{
		"empty": FS(""), "not a zip file": FS("no"),
		"damaged data": FS(good[:40] + "\xff\xff\xff\xff" + good[44:]),
	} {
		if _, err := fs.ReadFile(f, "a"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	for _, name := range []string{"../a", "b"} {
		if _, err := FS(good).Open(name); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
