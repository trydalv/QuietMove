//go:build caissa

// Command bridge is compiled as a C archive for Swift. Every call takes and
// returns UTF-8 JSON. Release each returned string with QMFree.
package main

// #include <stdlib.h>
import "C"

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
	"unsafe"

	"chessgif/mobile"
	"chessgif/mobile/caissa"
)

var core = sync.OnceValues(func() (*mobile.Core, error) {
	engine, err := caissa.New()
	if err != nil {
		return nil, err
	}
	return mobile.New(engine), nil
})

func main() {}

// reply turns a panic into an error so a bad import cannot end the app.
func reply(run func() (any, error)) (out *C.char) {
	var result struct {
		Value any    `json:"value,omitempty"`
		Error string `json:"error,omitempty"`
	}
	func() {
		defer func() {
			if p := recover(); p != nil {
				result.Value, result.Error = nil, fmt.Sprint("internal error: ", p)
			}
		}()
		value, err := run()
		if err != nil {
			result.Error = err.Error()
			return
		}
		result.Value = value
	}()
	data, err := json.Marshal(result)
	if err != nil {
		data = []byte(`{"error":"could not encode the result"}`)
	}
	return C.CString(string(data))
}

//export QMGame
func QMGame(pgn *C.char) *C.char {
	text := C.GoString(pgn)
	return reply(func() (any, error) { return mobile.OpenGame(text) })
}

//export QMPieces
func QMPieces() *C.char {
	return reply(func() (any, error) { return mobile.Pieces() })
}

//export QMBadges
func QMBadges() *C.char {
	return reply(func() (any, error) { return mobile.Badges() })
}

// QMReview blocks until the review finishes or is cancelled.
//
//export QMReview
func QMReview(request *C.char) *C.char {
	text := C.GoString(request)
	return reply(func() (any, error) {
		var req mobile.Request
		if err := json.Unmarshal([]byte(text), &req); err != nil {
			return nil, err
		}
		c, err := core()
		if err != nil {
			return nil, err
		}
		return c.Review(req)
	})
}

//export QMProgress
func QMProgress() *C.char {
	return reply(func() (any, error) {
		c, err := core()
		if err != nil {
			return nil, err
		}
		return c.Progress(), nil
	})
}

//export QMCancel
func QMCancel() {
	if c, err := core(); err == nil {
		c.Cancel()
	}
}

// QMRest sets the pause between positions, in milliseconds.
//
//export QMRest
func QMRest(ms C.int) {
	if c, err := core(); err == nil {
		c.SetRest(time.Duration(ms) * time.Millisecond)
	}
}

//export QMFree
func QMFree(text *C.char) { C.free(unsafe.Pointer(text)) }
