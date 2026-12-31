package db

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

// migrationsFS 把 migrations 目录下的 SQL 脚本编进二进制。
// 文件命名:NNNN_描述.sql,按数字顺序执行;已执行过的不会重复执行。
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// schemaMigrationsTable 记录已经执行过的迁移脚本(类似 Flyway 的 history 表)。
const schemaMigrationsTable = `CREATE TABLE IF NOT EXISTS schema_migrations (
	version    INTEGER PRIMARY KEY,
	name       TEXT    NOT NULL DEFAULT '',
	applied_at TEXT    NOT NULL DEFAULT (datetime('now', 'localtime'))
)`

// migrate 执行所有尚未应用过的迁移脚本,每个脚本在一个事务里。
func migrate(pool *sql.DB) error {
	if _, err := pool.Exec(schemaMigrationsTable); err != nil {
		return fmt.Errorf("db: create schema_migrations: %w", err)
	}
	applied, err := appliedVersions(pool)
	if err != nil {
		return err
	}
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("db: read migrations: %w", err)
	}
	// fs.ReadDir 按文件名排序,所以 0001、0002 会按版本顺序执行。
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".sql") {
			continue
		}
		version, err := migrationVersion(name)
		if err != nil {
			return err
		}
		if applied[version] {
			continue
		}
		script, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("db: read migration %s: %w", name, err)
		}
		tx, err := pool.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(script)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("db: migration %s: %w", name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version, name) VALUES (?, ?)`, version, name); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("db: migration %s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("db: migration %s: %w", name, err)
		}
	}
	return nil
}

// migrationVersion 从文件名 "<数字>_描述.sql" 中取出数字版本号。
func migrationVersion(name string) (int, error) {
	prefix, _, _ := strings.Cut(name, "_")
	version, err := strconv.Atoi(prefix)
	if err != nil {
		return 0, fmt.Errorf("db: migration %s: 文件名要以数字版本号开头,如 0001_init.sql", name)
	}
	return version, nil
}

// appliedVersions 读出已经执行过的迁移版本号。
func appliedVersions(pool *sql.DB) (map[int]bool, error) {
	rows, err := pool.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("db: read schema_migrations: %w", err)
	}
	defer rows.Close()
	applied := map[int]bool{}
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	return applied, rows.Err()
}
