package otp

import (
	"context"
	"net"
	"testing"
	"time"

	"gogram/internal/config"
)

func TestSendCodeStopsWhenServerHangs(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	host, port, _ := net.SplitHostPort(ln.Addr().String())
	m := NewSMTPMailer(config.SMTP{Host: host, Port: port, From: "no-reply@gogram.test"})

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- m.SendCode(ctx, "ali@x.com", "123456") }()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected an error from a silent server")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("SendCode did not respect the deadline")
	}
}
