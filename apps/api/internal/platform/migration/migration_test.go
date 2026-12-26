package migration

import (
	"testing"
	"testing/fstest"

	"github.com/datasnoop/datasnoop/apps/api/migrations"
)

func TestLoadReadsEmbeddedMigrationsInVersionOrder(t *testing.T) {
	loaded, err := load(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) < 3 {
		t.Fatalf("loaded %d migrations, want at least 3", len(loaded))
	}
	for index, item := range loaded {
		if item.version != int64(index+1) || item.sql == "" {
			t.Errorf("migration %d is %q with version %d", index, item.name, item.version)
		}
	}
}

func TestLoadRejectsAmbiguousMigrations(t *testing.T) {
	content := &fstest.MapFile{Data: []byte("SELECT 1;")}
	for name, files := range map[string]fstest.MapFS{
		"no files":          {},
		"no version":        {"telemetry.up.sql": content},
		"duplicate version": {"000001_first.up.sql": content, "000001_second.up.sql": content},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := load(files); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
