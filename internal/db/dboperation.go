package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// custom_hbase_table_info.customType 的取值。
const (
	CustomTypeString        = 1 // 字符串
	CustomTypeBigEndianLong = 2 // 大端 8 字节 long
)

// ErrNotFound 表示没有查到记录(可用 errors.Is 判断)。
var ErrNotFound = errors.New("db: record not found")

// CustomHBaseTableInfo 对应表 custom_hbase_table_info 的一行:
// 某张 HBase 表里一个列(cf + cq)的自定义数据类型。
type CustomHBaseTableInfo struct {
	ID         int64
	Namespace  string // HBase namespace,默认 ""
	TableName  string // HBase 表名,默认 ""
	CF         string // 列族,默认 ""
	CQ         string // 列限定符,默认 ""
	CustomType int    // 1 字符串,2 大端 long,默认 1
}

// HBaseService 对应表 hbase_service 的一行:一个 HBase 集群的连接信息。
type HBaseService struct {
	ID        int64
	Name      string // 服务显示名
	ZKQuorum  string // ZooKeeper 地址,如 "zk1:2181,zk2:2181"
	ZKRoot    string // ZooKeeper 根路径,默认 "/hbase"
	LastUsed  int64  //上一次使用 1 是 0 否
	Remark    string // 备注
	CreatedAt string // 创建时间(本地时间文本,只读)
	UpdatedAt string // 更新时间(本地时间文本,只读)
}

// ---- custom_hbase_table_info ----

// SaveCustomTableInfo 保存一条列类型配置:同一 (namespace, table_name, cf, cq)
// 已存在时更新 customType,否则插入;返回带 ID 的记录。
func (d *DB) SaveCustomTableInfo(ctx context.Context, c CustomHBaseTableInfo) (CustomHBaseTableInfo, error) {
	const q = `
INSERT INTO custom_hbase_table_info (namespace, table_name, cf, cq, customType)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (namespace, table_name, cf, cq) DO UPDATE SET customType = excluded.customType
RETURNING id`
	if err := d.QueryRowContext(ctx, q, c.Namespace, c.TableName, c.CF, c.CQ, c.CustomType).Scan(&c.ID); err != nil {
		return CustomHBaseTableInfo{}, err
	}
	return c, nil
}

// ListCustomTableInfos 返回所有自定义列类型配置。
func (d *DB) ListCustomTableInfos(ctx context.Context) ([]CustomHBaseTableInfo, error) {
	const q = `SELECT id, namespace, table_name, cf, cq, customType
FROM custom_hbase_table_info
ORDER BY namespace, table_name, cf, cq`
	return d.queryCustomTableInfos(ctx, q)
}

// ListCustomTableInfosByTable 返回某张表(namespace + table_name)的列类型配置。
func (d *DB) ListCustomTableInfosByTable(ctx context.Context, namespace, tableName string) ([]CustomHBaseTableInfo, error) {
	const q = `SELECT id, namespace, table_name, cf, cq, customType
FROM custom_hbase_table_info
WHERE namespace = ? AND table_name = ?
ORDER BY cf, cq`
	return d.queryCustomTableInfos(ctx, q, namespace, tableName)
}

func (d *DB) queryCustomTableInfos(ctx context.Context, q string, args ...any) ([]CustomHBaseTableInfo, error) {
	rows, err := d.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var infos []CustomHBaseTableInfo
	for rows.Next() {
		var c CustomHBaseTableInfo
		if err := rows.Scan(&c.ID, &c.Namespace, &c.TableName, &c.CF, &c.CQ, &c.CustomType); err != nil {
			return nil, err
		}
		infos = append(infos, c)
	}
	return infos, rows.Err()
}

// DeleteCustomTableInfo 按主键删除一条列类型配置。
func (d *DB) DeleteCustomTableInfo(ctx context.Context, id int64) error {
	_, err := d.ExecContext(ctx, `DELETE FROM custom_hbase_table_info WHERE id = ?`, id)
	return err
}

// ---- hbase_service ----

// SaveHBaseService 新增或更新一个 HBase 服务,返回保存后的完整记录。
// ID 为 0 时新增(返回数据库生成的 ID 与时间),否则按 ID 更新。
func (d *DB) SaveHBaseService(ctx context.Context, s HBaseService) (HBaseService, error) {
	if s.ID == 0 {
		const q = `
INSERT INTO hbase_service (name, zk_quorum, zk_root, remark)
VALUES (?, ?, ?, ?)
RETURNING id, created_at, updated_at`
		err := d.QueryRowContext(ctx, q, s.Name, s.ZKQuorum, s.ZKRoot, s.Remark).
			Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return HBaseService{}, err
		}
		return s, nil
	}
	const q = `
UPDATE hbase_service
SET name = ?, zk_quorum = ?, zk_root = ?, remark = ?, updated_at = datetime('now', 'localtime')
WHERE id = ?
RETURNING created_at, updated_at`
	err := d.QueryRowContext(ctx, q, s.Name, s.ZKQuorum, s.ZKRoot, s.Remark, s.ID).
		Scan(&s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return HBaseService{}, fmt.Errorf("%w: hbase_service %d", ErrNotFound, s.ID)
	}
	if err != nil {
		return HBaseService{}, err
	}
	return s, nil
}

// GetHBaseService 按 ID 取一条服务;不存在时返回包装了 ErrNotFound 的错误。
func (d *DB) GetHBaseService(ctx context.Context, id int64) (HBaseService, error) {
	const q = `SELECT id, name, zk_quorum, zk_root, remark, created_at, updated_at
FROM hbase_service WHERE id = ?`
	s, err := scanHBaseService(d.QueryRowContext(ctx, q, id))
	if errors.Is(err, sql.ErrNoRows) {
		return HBaseService{}, fmt.Errorf("%w: hbase_service %d", ErrNotFound, id)
	}
	if err != nil {
		return HBaseService{}, err
	}
	return s, nil
}

// ListHBaseServices 返回所有 HBase 服务,按名称排序。
func (d *DB) ListHBaseServices(ctx context.Context) ([]HBaseService, error) {
	const q = `SELECT id, name, zk_quorum, zk_root, remark, created_at, updated_at
FROM hbase_service ORDER BY name, id`
	rows, err := d.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var services []HBaseService
	for rows.Next() {
		s, err := scanHBaseService(rows)
		if err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, rows.Err()
}

// DeleteHBaseService 按 ID 删除一个服务。
func (d *DB) DeleteHBaseService(ctx context.Context, id int64) error {
	_, err := d.ExecContext(ctx, `DELETE FROM hbase_service WHERE id = ?`, id)
	return err
}

// scanHBaseService 同时适配 *sql.Row 和 *sql.Rows(两者都有 Scan 方法)。
func scanHBaseService(row interface{ Scan(...any) error }) (HBaseService, error) {
	var s HBaseService
	err := row.Scan(&s.ID, &s.Name, &s.ZKQuorum, &s.ZKRoot, &s.Remark, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}
