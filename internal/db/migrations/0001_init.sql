-- 0001_init.sql: 创建应用的全部表。
-- 已发布的迁移脚本不再修改;以后改表结构请新增 0002_xxx.sql。

-- 自定义 HBase 列的数据类型:一个列(cf + cq)一条配置。
CREATE TABLE IF NOT EXISTS custom_hbase_table_info (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	namespace  TEXT    NOT NULL DEFAULT '',
	table_name TEXT    NOT NULL DEFAULT '',
	cf         TEXT    NOT NULL DEFAULT '',
	cq         TEXT    NOT NULL DEFAULT '',
	customType INTEGER NOT NULL DEFAULT 1, -- 1 字符串,2 大端 long
	UNIQUE (namespace, table_name, cf, cq)
);

-- HBase 服务(连接)信息。
CREATE TABLE IF NOT EXISTS hbase_service (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT    NOT NULL DEFAULT '',
	zk_quorum  TEXT    NOT NULL DEFAULT '',
	zk_root    TEXT    NOT NULL DEFAULT '/hbase',
    last_used  INTEGER NOT NULL DEFAULT 0,
	remark     TEXT    NOT NULL DEFAULT '',
	created_at TEXT    NOT NULL DEFAULT (datetime('now', 'localtime')),
	updated_at TEXT    NOT NULL DEFAULT (datetime('now', 'localtime'))
);
