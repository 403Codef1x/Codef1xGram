package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/codef1x/Codef1xGram/core/model"
)

func TestUpdatePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "codef1x.json")

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	err = st.Update(func(state *model.State) error {
		state.Settings["appearance.theme"] = "dark"
		state.Servers = append(state.Servers, model.Server{
			ID:       "one",
			Name:     "Test",
			Protocol: model.ProtocolVLESS,
			Address:  "example.com",
			Port:     443,
		})
		return nil
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}

	snapshot := reopened.Snapshot()
	if snapshot.Settings["appearance.theme"] != "dark" {
		t.Fatalf("settings = %+v", snapshot.Settings)
	}
	if len(snapshot.Servers) != 1 || snapshot.Servers[0].ID != "one" {
		t.Fatalf("servers = %+v", snapshot.Servers)
	}
}

func TestUpdateRollsBackOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "codef1x.json")
	st, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	wantErr := os.ErrInvalid
	err = st.Update(func(state *model.State) error {
		state.Settings["appearance.theme"] = "dark"
		return wantErr
	})
	if err != wantErr {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}

	if _, ok := st.Snapshot().Settings["appearance.theme"]; ok {
		t.Fatal("failed update changed the state")
	}
}

func TestCorruptFileIsPreserved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "codef1x.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if len(st.Snapshot().Servers) != 0 {
		t.Fatal("corrupt state was not reset")
	}
	if _, err := os.Stat(path + ".corrupt"); err != nil {
		t.Fatalf("corrupt copy is missing: %v", err)
	}
}
