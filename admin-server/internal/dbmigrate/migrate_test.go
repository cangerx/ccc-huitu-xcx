package dbmigrate

import (
	"context"
	"testing"
	"testing/fstest"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestApplyUpAppliesPendingAndSkipsApplied(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	source := fstest.MapFS{
		"migrations/000001_create_widgets.up.sql": &fstest.MapFile{Data: []byte(`
CREATE TABLE widgets (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
INSERT INTO widgets (id, name) VALUES (1, 'alpha;beta');
`)},
		"migrations/000001_create_widgets.down.sql": &fstest.MapFile{Data: []byte(`DROP TABLE widgets;`)},
		"migrations/000002_add_status.up.sql":       &fstest.MapFile{Data: []byte(`ALTER TABLE widgets ADD COLUMN status TEXT DEFAULT 'new';`)},
	}

	applied, err := ApplyUp(context.Background(), db, source, "migrations")
	if err != nil {
		t.Fatalf("ApplyUp first run: %v", err)
	}
	if len(applied) != 2 {
		t.Fatalf("expected 2 applied migrations, got %d", len(applied))
	}

	var count int64
	if err := db.Table("widgets").Where("name = ?", "alpha;beta").Count(&count).Error; err != nil {
		t.Fatalf("query widgets: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected inserted widget, got count=%d", count)
	}

	applied, err = ApplyUp(context.Background(), db, source, "migrations")
	if err != nil {
		t.Fatalf("ApplyUp second run: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("expected no migrations on second run, got %d", len(applied))
	}
}

func TestApplyUpDetectsChecksumMismatch(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	source := fstest.MapFS{
		"000001_create_widgets.up.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE widgets (id INTEGER PRIMARY KEY);`)},
	}
	if _, err := ApplyUp(context.Background(), db, source, "."); err != nil {
		t.Fatalf("ApplyUp original: %v", err)
	}

	changed := fstest.MapFS{
		"000001_create_widgets.up.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE widgets (id INTEGER PRIMARY KEY, name TEXT);`)},
	}
	if _, err := ApplyUp(context.Background(), db, changed, "."); err == nil {
		t.Fatalf("expected checksum mismatch")
	}
}

func TestLoadUpMigrationsRejectsDuplicateVersion(t *testing.T) {
	source := fstest.MapFS{
		"000001_a.up.sql": &fstest.MapFile{Data: []byte(`SELECT 1;`)},
		"000001_b.up.sql": &fstest.MapFile{Data: []byte(`SELECT 2;`)},
	}
	if _, err := loadUpMigrations(source, "."); err == nil {
		t.Fatalf("expected duplicate migration version error")
	}
}
