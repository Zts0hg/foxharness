package app

import (
	"errors"
	"testing"
)

/* TestRetireConnection checks admission and failure before irreversible retirement. */
func TestRetireConnection(t *testing.T) {
	a := &InteractiveRuntimeApplication{model: "active"}
	prepared, published := false, false
	replace := func() error {
		return a.ReplaceConnection("", "", "", func() error { prepared = true; return errors.New("removal failed") }, func() { published = true })
	}
	a.scenarioGate.RLock()
	e := replace()
	a.scenarioGate.RUnlock()
	if e == nil || prepared || published {
		t.Fatal("changed a busy route")
	}
	a.runMu.Lock()
	e = replace()
	a.runMu.Unlock()
	if e == nil || prepared || published {
		t.Fatal("admitted during run")
	}
	if e = replace(); e == nil || !prepared || published || a.model != "active" {
		t.Fatal("published a failed removal")
	}
}
