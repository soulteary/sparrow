// Copyright 2017 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package websocket

import (
	"bytes"
	"compress/flate"
	"testing"
)

var preparedMessageTests = []struct {
	messageType            int
	isServer               bool
	enableWriteCompression bool
	compressionLevel       int
}{
	// Server
	{TextMessage, true, false, flate.BestSpeed},
	{TextMessage, true, true, flate.BestSpeed},
	{TextMessage, true, true, flate.BestCompression},
	{PingMessage, true, false, flate.BestSpeed},
	{PingMessage, true, true, flate.BestSpeed},

	// Client
	{TextMessage, false, false, flate.BestSpeed},
	{TextMessage, false, true, flate.BestSpeed},
	{TextMessage, false, true, flate.BestCompression},
	{PingMessage, false, false, flate.BestSpeed},
	{PingMessage, false, true, flate.BestSpeed},
}

func TestPreparedMessage(t *testing.T) {
	for _, tt := range preparedMessageTests {
		var data = []byte("this is a test")
		var buf bytes.Buffer
		c := newTestConn(nil, &buf, tt.isServer)
		if tt.enableWriteCompression {
			c.newCompressionWriter = compressNoContextTakeover
		}
		c.SetCompressionLevel(tt.compressionLevel)

		if err := c.WriteMessage(tt.messageType, data); err != nil {
			t.Fatal(err)
		}
		want := normalizedFrame(t, buf.Bytes(), tt.isServer)

		pm, err := NewPreparedMessage(tt.messageType, data)
		if err != nil {
			t.Fatal(err)
		}

		// Scribble on data to ensure that NewPreparedMessage takes a snapshot.
		copy(data, "hello world")

		buf.Reset()
		if err := c.WritePreparedMessage(pm); err != nil {
			t.Fatal(err)
		}
		got := normalizedFrame(t, buf.Bytes(), tt.isServer)

		if got != want {
			t.Errorf("write message != prepared message for %+v", tt)
		}
	}
}

// Compare the complete short frames after undoing the per-write random
// client mask. The mask bit, opcode, compression bit and size must match.
func normalizedFrame(t *testing.T, b []byte, server bool) string {
	t.Helper()
	if len(b) < 2 || (b[1]&0x80 != 0) == server || b[1]&0x7f >= 126 {
		t.Fatalf("invalid short frame %x", b)
	}
	if server {
		return string(b)
	}
	if len(b) != 6+int(b[1]&0x7f) {
		t.Fatalf("invalid masked length %d", len(b))
	}
	out := append([]byte(nil), b[:2]...)
	for i, v := range b[6:] {
		out = append(out, v^b[2+i%4])
	}
	return string(out)
}
