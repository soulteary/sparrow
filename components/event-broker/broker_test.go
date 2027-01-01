package EventBroker

import (
	"bytes"
	"context"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEventFormat(t *testing.T) {
	var buf bytes.Buffer
	for _, p := range []any{"a\rb\nc", []byte("hello"), map[string]int{"id": 42}, "[DONE]"} {
		if err := writeEvent(&buf, p); err != nil {
			t.Fatal(err)
		}
	}
	if expected := "data:a\\rb\ndata:c\n\ndata:hello\n\ndata:{\"id\":42}\n\ndata:[DONE]\n\n"; buf.String() != expected {
		t.Fatalf("got %q", buf.String())
	}
}

func TestDisconnectWhileIdle(t *testing.T) {
	broker := NewBroker(-1)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		broker.Serve(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", "/", nil), make(EventChan))
	}()
	sub := <-broker.Connect
	cancel()
	select {
	case disconnected := <-broker.Disconnect:
		if disconnected != sub {
			t.Fatal("disconnected the wrong client")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("client hung while waiting for the next event")
	}
	<-done
}
