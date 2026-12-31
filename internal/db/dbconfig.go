// Package db 是本应用的 SQLite 存储层。
//
// 数据库文件位于用户主目录的 ~/.hbasegui/hbasegui.db,首次打开时自动创建
// 目录、文件和表。SQLite 用 Wails 自带的纯 Go 驱动 modernc.org/sqlite,
// 不需要 C 编译器,直接用标准库 database/sql 操作。
//
// 本文件只负责打开数据库和连接配置;建表由 migrate.go 按 migrations 下的
// 脚本执行,两张表的读写方法在 dboperation.go。
package db

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const (
	appDirName = ".hbasegui"
	dbFileName = "hbasegui.db"
	driverName = "sqlite"

	// 连接参数:等锁 5 秒、WAL 日志、开启外键约束、事务一开始就拿写锁。
	dsnQuery = "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_txlock=immediate"
)

// DB 包装 *sql.DB,并提供两张表的读写方法(见 dboperation.go)。并发安全,整个应用只开一个实例。
type DB struct {
	*sql.DB
}

// Open 打开用户主目录下的 ~/.hbasegui/hbasegui.db,
// 不存在时创建目录和文件,并保证表已建立。
func Open() (*DB, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("db: find user home dir: %w", err)
	}
	return OpenFile(filepath.Join(home, appDirName, dbFileName))
}

// OpenFile 打开 path 指定的数据库文件(不存在时连同目录一起创建),
// 并保证表已建立。测试时可传入临时目录里的路径。
func OpenFile(path string) (*DB, error) {
	source, err := fileDSN(path)
	if err != nil {
		return nil, fmt.Errorf("db: open %s: %w", path, err)
	}
	pool, err := sql.Open(driverName, source)
	if err != nil {
		return nil, fmt.Errorf("db: open %s: %w", path, err)
	}
	// SQLite 同一时刻只有一个写者,单连接最省心,不会遇到 database is locked。
	pool.SetMaxOpenConns(1)
	if err := pool.Ping(); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: open %s: %w", path, err)
	}
	if err := migrate(pool); err != nil {
		pool.Close()
		return nil, err
	}
	return &DB{DB: pool}, nil
}

// fileDSN 把文件路径转成 modernc.org/sqlite 的 file: URI,并创建所在目录。
func fileDSN(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return "", err
	}
	slash := filepath.ToSlash(abs)
	if !strings.HasPrefix(slash, "/") {
		slash = "/" + slash // Windows 的 C:/... 要补成 /C:/... 才是合法 URI
	}
	u := url.URL{Scheme: "file", Path: slash, RawQuery: dsnQuery}
	return u.String(), nil
}
