// Package icudata shows the files of ICU's data, which scripts/icuzip packs.
//
// ICU can read an archive of its own as a whole, but then PHP's memory would
// hold every locale for a script that needs one. Without that, ICU opens the
// files that it needs, by the names that the archive has for them.
package icudata

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"strings"
	"sync"
)

// FS returns the files of a zip file. A malformed one has an error for each
// of them. What a script opened stays in memory for the next one.
func FS(zipped string) fs.FS {
	return archive(sync.OnceValues(func() (*contents, error) {
		z, err := zip.NewReader(strings.NewReader(zipped), int64(len(zipped)))
		if err != nil {
			return nil, err
		}
		c := &contents{z, make(map[string]func() (string, error), len(z.File))}
		for _, f := range z.File {
			c.files[f.Name] = sync.OnceValues(func() (string, error) { return read(f) })
		}
		return c, nil
	}))
}

func read(f *zip.File) (string, error) {
	r, err := f.Open()
	if err != nil {
		return "", err
	}
	defer func() { _ = r.Close() }() // It was only read.
	var data strings.Builder
	_, err = io.Copy(&data, r)
	return data.String(), err
}

type archive func() (*contents, error)

type contents struct {
	zip   *zip.Reader
	files map[string]func() (string, error)
}

func (a archive) Open(name string) (fs.File, error) {
	fail := func(err error) (fs.File, error) { return nil, &fs.PathError{Op: "open", Path: name, Err: err} }
	if !fs.ValidPath(name) {
		return fail(fs.ErrInvalid)
	}
	c, err := a()
	if err != nil {
		return fail(err)
	}
	// A directory comes as package zip has it.
	f, err := c.zip.Open(name)
	if data := c.files[name]; err == nil && data != nil {
		text, err := data()
		if err != nil {
			return fail(errors.Join(err, f.Close()))
		}
		return &file{f, strings.NewReader(text)}, nil
	}
	return f, err
}

// file can seek, unlike one of package zip.
type file struct {
	fs.File
	*strings.Reader
}

func (f *file) Read(p []byte) (int, error) { return f.Reader.Read(p) }
