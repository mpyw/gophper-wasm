//go:build windows

package base

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"syscall"
	"unsafe"
)

// This file is not generated: wasm2go guards linear memories on Linux and
// macOS only, and this is the same layout for Windows (see
// linearmem_guard.go). The whole range an access can reach is reserved, and
// only the instance's own pages are committed, so that every other access
// faults and ends as the out-of-bounds trap.

const linearMemoryReserve = linearMemoryLimit + linearMemoryGuard

const guardedLinearMemory = unsafe.Sizeof(uintptr(0)) == 8

const (
	memCommit     = 0x1000
	memReserve    = 0x2000
	memDecommit   = 0x4000
	memRelease    = 0x8000
	pageNoAccess  = 0x01
	pageReadWrite = 0x04
	osPageSize    = 4096
)

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	virtualAlloc   = kernel32.NewProc("VirtualAlloc")
	virtualFree    = kernel32.NewProc("VirtualFree")
	virtualProtect = kernel32.NewProc("VirtualProtect")
)

// linearMappings records the length of every reservation, by its address.
var linearMappings = struct {
	sync.Mutex
	length map[uintptr]uint64
}{length: map[uintptr]uint64{}}

func newLinearMemory(minBytes, capBytes, limit uint64) (mem, reserve []byte, err error) {
	if !guardedLinearMemory {
		mem, err = heapLinearMemory(minBytes, capBytes)
		return mem, nil, err
	}
	minBytes = min(minBytes, limit)
	size := limit + linearMemoryGuard
	addr, _, errno := virtualAlloc.Call(0, uintptr(size), memReserve, pageNoAccess)
	if addr == 0 {
		return nil, nil, fmt.Errorf("reserving linear memory: %w", errno)
	}
	linearMappings.Lock()
	linearMappings.length[addr] = size
	linearMappings.Unlock()
	// The address comes from the system, not from the Go heap.
	reserve = unsafe.Slice(*(**byte)(unsafe.Pointer(&addr)), size)
	if err := commitLinearMemory(reserve, 0, minBytes); err != nil {
		return nil, nil, errors.Join(err, releaseReservation(reserve))
	}
	return reserve[:minBytes:minBytes], reserve, nil
}

func heapLinearMemory(minBytes, capBytes uint64) ([]byte, error) {
	if minBytes > math.MaxInt {
		return nil, fmt.Errorf("a linear memory of %d bytes is larger than this host's address space", minBytes)
	}
	if capBytes > math.MaxInt {
		capBytes = minBytes
	}
	return make([]byte, minBytes, capBytes), nil
}

// commitLinearMemory makes reserve[from:to] readable and writable. Pages
// committed for the first time read as zero.
func commitLinearMemory(reserve []byte, from, to uint64) error {
	if from >= to {
		return nil
	}
	start := uintptr(unsafe.Pointer(unsafe.SliceData(reserve))) + uintptr(from)
	if r, _, errno := virtualAlloc.Call(start, uintptr(to-from), memCommit, pageReadWrite); r == 0 {
		return fmt.Errorf("committing linear memory: %w", errno)
	}
	return nil
}

// decommitLinearMemory makes reserve[from:to] inaccessible again, keeping
// what the pages hold.
func decommitLinearMemory(reserve []byte, from, to uint64) error {
	if from >= to {
		return nil
	}
	start := uintptr(unsafe.Pointer(unsafe.SliceData(reserve))) + uintptr(from)
	var old uint32
	if r, _, errno := virtualProtect.Call(start, uintptr(to-from), pageNoAccess, uintptr(unsafe.Pointer(&old))); r == 0 {
		return fmt.Errorf("closing linear memory: %w", errno)
	}
	return nil
}

func releaseLinearMemory(mem []byte) {
	if !guardedLinearMemory {
		return
	}
	if err := releaseReservation(mem); err != nil {
		panic("wasm2go: " + err.Error())
	}
}

func releaseReservation(mem []byte) error {
	addr := uintptr(unsafe.Pointer(unsafe.SliceData(mem)))
	linearMappings.Lock()
	_, ok := linearMappings.length[addr]
	delete(linearMappings.length, addr)
	linearMappings.Unlock()
	if !ok {
		return fmt.Errorf("releasing linear memory: %#x is not the start of a linear memory mapping", addr)
	}
	if r, _, errno := virtualFree.Call(addr, 0, memRelease); r == 0 {
		return fmt.Errorf("releasing linear memory: %w", errno)
	}
	return nil
}

func isLinearMapping(mem []byte) bool {
	_, ok := linearMappingReservation(mem)
	return ok
}

func linearMappingReservation(mem []byte) ([]byte, bool) {
	if len(mem) == 0 {
		return nil, false
	}
	base := unsafe.SliceData(mem)
	linearMappings.Lock()
	length, ok := linearMappings.length[uintptr(unsafe.Pointer(base))]
	linearMappings.Unlock()
	if !ok {
		return nil, false
	}
	return unsafe.Slice(base, length), true
}

// zeroLinearPages zeroes b, a part of a reservation, by decommitting the
// whole pages it spans and committing them again. It reports false, having
// changed nothing, when b spans no whole page or the system refuses.
func zeroLinearPages(b []byte) bool {
	if !guardedLinearMemory {
		return false
	}
	start := uintptr(unsafe.Pointer(unsafe.SliceData(b)))
	lo := (start+osPageSize-1)&^(osPageSize-1) - start
	hi := (start+uintptr(len(b)))&^(osPageSize-1) - start
	if hi <= lo || hi > uintptr(len(b)) {
		return false
	}
	if r, _, _ := virtualFree.Call(start+lo, hi-lo, memDecommit); r == 0 {
		return false
	}
	if r, _, errno := virtualAlloc.Call(start+lo, hi-lo, memCommit, pageReadWrite); r == 0 {
		// The pages are gone, so there is no going back.
		panic("wasm2go: committing zeroed linear memory: " + errno.Error())
	}
	clear(b[:lo])
	clear(b[hi:])
	return true
}
