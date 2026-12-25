package main

import "testing"

func TestCannotSendAgainWhileRequestIsPending(t *testing.T) {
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
	finished, _ := pending.Update(responseMsg{})
	if _, next := finished.(model).startRequestModel(); next == nil {
		t.Fatal("could not send again after completion")
	}
}
