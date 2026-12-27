//go:build caissa

// Package caissa connects the shared reviewer to the engine linked into the
// app. Build it with scripts/mobile.sh, which supplies the native library.
package caissa

// #cgo CFLAGS: -I${SRCDIR}/../engine
// #include <stdlib.h>
// #include "engine.h"
import "C"

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"unsafe"

	"chessgif/analysis"
)

// Fingerprint names the engine source, network and instruction set. The build
// script sets it from the same pins it verifies.
var Fingerprint string

func New() (analysis.Engine, error) { return analysis.NewUCIStream(Fingerprint, dial) }

func dial(ctx context.Context) (io.ReadWriteCloser, error) {
	if C.qm_engine_open() != 0 {
		return nil, fmt.Errorf("the engine is already in use")
	}
	c := &conn{}
	context.AfterFunc(ctx, func() { c.Close() })
	return c, nil
}

// conn closes the process-wide engine exactly once, so a late cancellation of
// a finished search can never stop the next one.
type conn struct {
	once    sync.Once
	pending string
}

func (c *conn) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	n := C.qm_engine_read((*C.char)(unsafe.Pointer(&p[0])), C.int(len(p)))
	if n <= 0 {
		return 0, io.EOF
	}
	return int(n), nil
}

func (c *conn) Write(p []byte) (int, error) {
	c.pending += string(p)
	for {
		line, rest, found := strings.Cut(c.pending, "\n")
		if !found {
			return len(p), nil
		}
		c.pending = rest
		text := C.CString(line)
		result := C.qm_engine_send(text)
		C.free(unsafe.Pointer(text))
		if result != 0 {
			return 0, io.ErrClosedPipe
		}
	}
}

func (c *conn) Close() error {
	c.once.Do(func() { C.qm_engine_close() })
	return nil
}
