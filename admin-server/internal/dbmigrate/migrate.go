package dbmigrate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
)

const schemaMigrationsTable = "schema_migrations"

var upMigrationNameRE = regexp.MustCompile(`^(\d+)_([a-zA-Z0-9_\-]+)\.up\.sql$`)

// AppliedMigration describes a migration that was applied in this run.
type AppliedMigration struct {
	Version  uint64
	Name     string
	Checksum string
}

type migrationFile struct {
	Version  uint64
	Name     string
	Path     string
	SQL      string
	Checksum string
}

type schemaMigration struct {
	Version  uint64
	Name     string
	Checksum string
	Applied  time.Time
}

// ApplyUp applies all pending *.up.sql migrations from dir inside source.
// Already-applied migrations are checksum-verified so historical migration files stay immutable.
func ApplyUp(ctx context.Context, db *gorm.DB, source fs.FS, dir string) ([]AppliedMigration, error) {
	if db == nil {
		return nil, errors.New("db is nil")
	}
	if source == nil {
		return nil, errors.New("migration source is nil")
	}
	if dir == "" {
		dir = "."
	}

	migrations, err := loadUpMigrations(source, dir)
	if err != nil {
		return nil, err
	}
	if len(migrations) == 0 {
		return nil, fmt.Errorf("no migration files found in %s", dir)
	}

	db = db.WithContext(ctx)
	if err := ensureSchemaMigrationsTable(db); err != nil {
		return nil, err
	}

	applied, err := loadAppliedMigrations(db)
	if err != nil {
		return nil, err
	}

	var appliedNow []AppliedMigration
	for _, migration := range migrations {
		if existing, ok := applied[migration.Version]; ok {
			if existing.Checksum != migration.Checksum {
				return appliedNow, fmt.Errorf("migration %06d checksum mismatch: database=%s file=%s", migration.Version, existing.Checksum, migration.Checksum)
			}
			continue
		}
		if err := applyOne(db, migration); err != nil {
			return appliedNow, err
		}
		appliedNow = append(appliedNow, AppliedMigration{
			Version:  migration.Version,
			Name:     migration.Name,
			Checksum: migration.Checksum,
		})
	}
	return appliedNow, nil
}

func loadUpMigrations(source fs.FS, dir string) ([]migrationFile, error) {
	entries, err := fs.ReadDir(source, dir)
	if err != nil {
		return nil, fmt.Errorf("read migration dir %s: %w", dir, err)
	}

	seen := make(map[uint64]string)
	var migrations []migrationFile
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		matches := upMigrationNameRE.FindStringSubmatch(name)
		if len(matches) == 0 {
			continue
		}
		version, err := strconv.ParseUint(matches[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse migration version %s: %w", name, err)
		}
		if previous, ok := seen[version]; ok {
			return nil, fmt.Errorf("duplicate migration version %06d: %s and %s", version, previous, name)
		}
		seen[version] = name

		path := filepath.ToSlash(filepath.Join(dir, name))
		content, err := fs.ReadFile(source, path)
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", path, err)
		}
		checksumBytes := sha256.Sum256(content)
		migrations = append(migrations, migrationFile{
			Version:  version,
			Name:     matches[2],
			Path:     path,
			SQL:      string(content),
			Checksum: hex.EncodeToString(checksumBytes[:]),
		})
	}

	sort.Slice(migrations, func(i, j int) bool { return migrations[i].Version < migrations[j].Version })
	return migrations, nil
}

func ensureSchemaMigrationsTable(db *gorm.DB) error {
	switch db.Dialector.Name() {
	case "mysql":
		return db.Exec("CREATE TABLE IF NOT EXISTS `schema_migrations` (`version` BIGINT UNSIGNED NOT NULL, `name` VARCHAR(255) NOT NULL, `checksum` CHAR(64) NOT NULL, `applied_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), PRIMARY KEY (`version`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci").Error
	default:
		return db.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, name TEXT NOT NULL, checksum TEXT NOT NULL, applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)").Error
	}
}

func loadAppliedMigrations(db *gorm.DB) (map[uint64]schemaMigration, error) {
	rows, err := db.Raw("SELECT version, name, checksum, applied_at FROM schema_migrations ORDER BY version").Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[uint64]schemaMigration)
	for rows.Next() {
		var row schemaMigration
		if err := rows.Scan(&row.Version, &row.Name, &row.Checksum, &row.Applied); err != nil {
			return nil, err
		}
		applied[row.Version] = row
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return applied, nil
}

func applyOne(db *gorm.DB, migration migrationFile) error {
	statements := splitSQLStatements(migration.SQL)
	if len(statements) == 0 {
		return fmt.Errorf("migration %s has no SQL statements", migration.Path)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		for i, stmt := range statements {
			if err := tx.Exec(stmt).Error; err != nil {
				return fmt.Errorf("apply migration %s statement %d: %w", migration.Path, i+1, err)
			}
		}
		if err := tx.Exec("INSERT INTO schema_migrations (version, name, checksum, applied_at) VALUES (?, ?, ?, ?)", migration.Version, migration.Name, migration.Checksum, time.Now()).Error; err != nil {
			return fmt.Errorf("record migration %s: %w", migration.Path, err)
		}
		return nil
	})
}

func splitSQLStatements(sqlText string) []string {
	var statements []string
	var b strings.Builder
	var quote rune
	var prev rune
	inLineComment := false
	inBlockComment := false

	runes := []rune(sqlText)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}

		if inLineComment {
			if ch == '\n' || ch == '\r' {
				inLineComment = false
			}
			b.WriteRune(ch)
			prev = ch
			continue
		}
		if inBlockComment {
			b.WriteRune(ch)
			if ch == '*' && next == '/' {
				b.WriteRune(next)
				i++
				inBlockComment = false
				prev = next
				continue
			}
			prev = ch
			continue
		}

		if quote == 0 {
			if ch == '-' && next == '-' && startsSQLComment(runes, i) {
				inLineComment = true
				b.WriteRune(ch)
				b.WriteRune(next)
				i++
				prev = next
				continue
			}
			if ch == '#' {
				inLineComment = true
				b.WriteRune(ch)
				prev = ch
				continue
			}
			if ch == '/' && next == '*' {
				inBlockComment = true
				b.WriteRune(ch)
				b.WriteRune(next)
				i++
				prev = next
				continue
			}
		}

		if quote != 0 {
			b.WriteRune(ch)
			if ch == quote && prev != '\\' {
				quote = 0
			}
			prev = ch
			continue
		}

		switch ch {
		case '\'', '"', '`':
			quote = ch
			b.WriteRune(ch)
		case ';':
			stmt := strings.TrimSpace(b.String())
			if stmt != "" && !onlySQLComments(stmt) {
				statements = append(statements, stmt)
			}
			b.Reset()
		default:
			b.WriteRune(ch)
		}
		prev = ch
	}

	stmt := strings.TrimSpace(b.String())
	if stmt != "" && !onlySQLComments(stmt) {
		statements = append(statements, stmt)
	}
	return statements
}

func startsSQLComment(runes []rune, idx int) bool {
	if idx+2 >= len(runes) {
		return true
	}
	return unicode.IsSpace(runes[idx+2])
}

func onlySQLComments(stmt string) bool {
	for {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			return true
		}
		if strings.HasPrefix(stmt, "--") {
			if pos := strings.IndexAny(stmt, "\r\n"); pos >= 0 {
				stmt = stmt[pos+1:]
				continue
			}
			return true
		}
		if strings.HasPrefix(stmt, "#") {
			if pos := strings.IndexAny(stmt, "\r\n"); pos >= 0 {
				stmt = stmt[pos+1:]
				continue
			}
			return true
		}
		if strings.HasPrefix(stmt, "/*") {
			if pos := strings.Index(stmt, "*/"); pos >= 0 {
				stmt = stmt[pos+2:]
				continue
			}
			return true
		}
		return false
	}
}
