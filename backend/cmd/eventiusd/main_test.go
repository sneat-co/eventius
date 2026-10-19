package main

import (
	"errors"
	"net/http"
	"os"
	"testing"
)

func TestMain_DefaultAddr(t *testing.T) {
	_ = os.Unsetenv("EVENTIUS_ADDR")
	_ = os.Unsetenv("EVENTIUS_PUBLIC_BASE_URL")
	oldServe := listenAndServe
	oldFatal := logFatalf
	defer func() {
		listenAndServe = oldServe
		logFatalf = oldFatal
	}()

	var capturedAddr string
	listenAndServe = func(addr string, handler http.Handler) error {
		capturedAddr = addr
		return nil
	}

	main()

	if capturedAddr != ":8080" {
		t.Fatalf("expected addr :8080, got %q", capturedAddr)
	}
}

func TestMain_CustomAddrAndError(t *testing.T) {
	t.Setenv("EVENTIUS_ADDR", ":9090")
	t.Setenv("EVENTIUS_PUBLIC_BASE_URL", "https://custom.eventius.app")
	oldServe := listenAndServe
	oldFatal := logFatalf
	defer func() {
		listenAndServe = oldServe
		logFatalf = oldFatal
	}()

	var fatalCalled bool
	listenAndServe = func(addr string, handler http.Handler) error {
		return errors.New("server crash")
	}
	logFatalf = func(format string, v ...any) {
		fatalCalled = true
	}

	main()

	if !fatalCalled {
		t.Fatal("expected logFatalf to be called")
	}
}
