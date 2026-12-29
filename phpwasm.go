// Package phpwasm holds PHP for github.com/mpyw/gophper to run: package php
// is PHP as Go code, and this package has the files it reads.
//
// PHP is compiled to WebAssembly (wasm32-wasip1) and translated to Go by
// github.com/goccy/wasm2go, so using it needs only Go. scripts/ rebuilds it
// from php-src, patches/ and compat/.
package phpwasm

import (
	"embed"
	"io/fs"

	"github.com/mpyw/gophper-wasm/internal/icudata"
	"github.com/mpyw/gophper-wasm/php/base"
)

// ABIVersion numbers the contract between PHP and its Go host: the "gophper"
// host functions it imports, the globals it exports, and the constants both
// sides share. ABI.md lists them. It changes whenever any of them does, and
// the host refuses another ABIVersion.
const ABIVersion = 5

// Flags are the addresses, in the memory of a PHP, of the variables through
// which the host interrupts it. ABI.md says what to write there.
type Flags struct {
	VMInterrupt, TimedOut, HardTimeout uint32
}

// FlagsOf returns the Flags of m. The variables are set up once PHP runs:
// each address holds a pointer to one.
func FlagsOf(m *base.Module) Flags {
	// The exported globals follow the stack pointer, in the order of the
	// linker's --export flags in scripts/build.sh.
	return Flags{VMInterrupt: uint32(m.G1), TimedOut: uint32(m.G2), HardTimeout: uint32(m.G3)}
}

// SSL holds OpenSSL's configuration (openssl.cnf) and the CA certificates
// (cert.pem, Mozilla's, as curl publishes them). The host mounts it at
// /etc/gophper/ssl, the OPENSSLDIR PHP is built with.
var SSL fs.FS = mustSub(sslFiles, "ssl")

//go:embed ssl/openssl.cnf ssl/cert.pem
var sslFiles embed.FS

// ICU holds ICU's data for every locale, which intl reads. The host mounts it
// at /etc/gophper/icu.
var ICU = icudata.FS(icuData)

//go:embed icu/icu.zip
var icuData string

// Licenses holds the license of each component of PHP, as <component>.txt.
// Whoever distributes a program with it must pass these on. README.md lists
// which applies to what.
var Licenses fs.FS = mustSub(licenseFiles, "licenses")

//go:embed licenses/*.txt
var licenseFiles embed.FS

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
