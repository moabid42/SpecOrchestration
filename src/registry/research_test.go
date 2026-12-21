package registry

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestUnknownStack(t *testing.T) {
	t.Setenv("SPOR_OFFLINE", "0") // Only the loopback TLS fixture is configured.
	t.Chdir(t.TempDir())
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Write([]byte("1.2 Routing"))
	}))
	defer server.Close()
	prior := client
	client = server.Client()
	defer func() { client = prior }()
	doc := Document{"Quill", "1.2", server.URL, "Routing", "2026-01-02", strings.TrimPrefix(server.URL, "https://")[:9], "", Hash("1.2 Routing"), "Keep routes stable."}
	lib := t.TempDir() + "/library.json"
	t.Setenv("SPOR_LIBRARY", lib)
	put(t, lib, JSON([]Document{doc}))
	os.Mkdir(".engineering", 0755)
	c := Component{"Quill", "api", "1.2", "api"}
	discover := func() {
		t.Helper()
		put(t, ".engineering/decisions.json", JSON([]Component{c}))
		if e := Discover(false, false); e != nil {
			t.Fatal(e)
		}
	}
	id := ID(c.Topic, c.Path)
	preview, err := ResolveInventory(Inventory{id: c}, Plan{}, true)
	if err != nil || preview.Index[id].Status != "pending" || calls.Load() != 0 {
		t.Fatalf("read-only discovery fetched evidence: %v %v", preview, err)
	}
	discover()
	body, err := os.ReadFile(Base + guide(id))
	if err != nil || !strings.Contains(string(body), doc.Summary) {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(Base + "sources.lock")
	discover()
	after, _ := os.ReadFile(Base + "sources.lock")
	if calls.Load() != 1 || string(before) != string(after) {
		t.Fatal("cache miss")
	}
	put(t, Base+"overrides.yaml", "{}")
	c.Version = "1.3"
	if e := os.Mkdir("api", 0755); e != nil {
		t.Fatal(e)
	}
	t.Setenv("SPOR_OFFLINE", "1")
	discover()
	var idx Index
	Read(Base+"index.yaml", &idx)
	if idx[id].Status != "pending" {
		t.Fatal(idx)
	}
	doc.Version = "1.3"
	doc.Snapshot = "1.3 Routing"
	doc.SHA256 = Hash(doc.Snapshot)
	doc.OfficialHost = "unofficial"
	put(t, lib, JSON([]Document{doc}))
	discover()
	Read(Base+"index.yaml", &idx)
	if idx[id].Status != "pending" {
		t.Fatal("unofficial accepted")
	}
	doc.OfficialHost = "127.0.0.1"
	other := doc
	other.Summary = "Break routes."
	put(t, lib, JSON([]Document{doc, other}))
	if Discover(false, false) == nil {
		t.Fatal("missed conflict")
	}
	put(t, lib, JSON([]Document{doc}))
	discover()
	if err := Check(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(Base + "overrides.yaml"); string(data) != "{}" {
		t.Fatal("override changed")
	}
}

func TestSnapshotVersionBoundary(t *testing.T) {
	lib := t.TempDir() + "/library.json"
	t.Setenv("SPOR_LIBRARY", lib)
	for text, valid := range map[string]bool{"11.20": false, "1.20": false, "1.2.0": false, "1.2-rc1": false, "v1.2.": true, "1.2": true} {
		snapshot := "Routing for " + text
		doc := Document{Topic: "quill", Version: "1.2", Source: "https://example.invalid/", OfficialHost: "example.invalid", Section: "Routing", Reviewed: "2026-01-01", Snapshot: snapshot, SHA256: Hash(snapshot), Summary: "Use routes"}
		put(t, lib, JSON([]Document{doc}))
		ref, _, _, err := research(Component{Topic: "quill", Version: "1.2"}, true)
		if err != nil || (ref.text != "") != valid {
			t.Errorf("%s: %v %v", text, ref, err)
		}
	}
}
