package main

import (
	"errors"
	"testing"
)

func TestCannotSendAgainWhileRequestIsPending(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	m := newModel()
	m.url.SetValue("http://localhost:12345")

	pending, first := m.startRequestModel()
	if !pending.loading || first == nil {
		t.Fatal("first send did not start")
	}
	if stillPending, second := pending.startRequestModel(); !stillPending.loading || second != nil {
		t.Fatal("second send did not leave the first request pending")
	}
	for _, err := range []error{nil, errors.New("request failed")} {
		finished, _ := pending.Update(responseMsg{err: err})
		if retry, next := finished.(model).startRequestModel(); !retry.loading || next == nil {
			t.Fatalf("could not send again after completion (err=%v)", err)
		}
	}
}
