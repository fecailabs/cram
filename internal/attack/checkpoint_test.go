package attack

import (
	"path/filepath"
	"testing"
)

func TestCheckpointRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state")
	saveCheckpoint(path, 42, []Found{{User: "a", Pass: "1"}, {User: "b", Pass: "2"}})

	watermark, found, ok := loadCheckpoint(path)
	if !ok {
		t.Fatal("load failed")
	}
	if watermark != 42 {
		t.Fatalf("watermark: %d", watermark)
	}
	if len(found) != 2 || found[0] != (Found{"a", "1"}) || found[1] != (Found{"b", "2"}) {
		t.Fatalf("found wrong: %+v", found)
	}
}

func TestCheckpointMissing(t *testing.T) {
	if _, _, ok := loadCheckpoint(filepath.Join(t.TempDir(), "absent")); ok {
		t.Fatal("missing file should report not ok")
	}
}
