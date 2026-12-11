package session

import (
	"encoding/json"
	"testing"
)

/* TestEmbeddedSourceDoesNotChangeCLILatestOrStoredEncoding keeps source selection additive. */
func TestEmbeddedSourceDoesNotChangeCLILatestOrStoredEncoding(t *testing.T) {
	work := t.TempDir()
	store := NewFileStoreWithHome(work, t.TempDir())
	cli, err := store.Create(CreateOptions{Source: SOURCECLI, WorkDir: work})
	if err != nil {
		t.Fatal(err)
	}
	embedded, err := store.Create(CreateOptions{Source: SOURCEEmbedded, WorkDir: work})
	if err != nil {
		t.Fatal(err)
	}
	latest, err := store.Latest(LookupOptions{Source: SOURCECLI})
	if err != nil || latest.ID != cli.ID {
		t.Fatalf("CLI latest=%#v/%v", latest, err)
	}
	listed, err := store.List(LookupOptions{Source: SOURCEEmbedded})
	if err != nil || len(listed) != 1 || listed[0].ID != embedded.ID {
		t.Fatalf("embedded list=%#v/%v", listed, err)
	}
	for _, source := range []Source{SOURCECLI, SOURCEFeishu, SOURCESubagent, SOURCEEmbedded} {
		raw, err := json.Marshal(source)
		if err != nil || string(raw) != `"`+string(source)+`"` {
			t.Fatalf("source encoding=%s/%v", raw, err)
		}
		var decoded Source
		if err := json.Unmarshal(raw, &decoded); err != nil || decoded != source {
			t.Fatalf("source roundtrip=%q/%v", decoded, err)
		}
	}
	if SOURCEEmbedded == SOURCECLI || SOURCEEmbedded != "embedded" {
		t.Fatalf("embedded source=%q", SOURCEEmbedded)
	}
}
