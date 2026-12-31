package db

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestOpenFileCreatesTablesAndCRUD(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sub", "hbasegui.db")

	d, err := OpenFile(path)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	defer d.Close()

	// 首次打开已建表:空库可以直接查询。
	services, err := d.ListHBaseServices(ctx)
	if err != nil {
		t.Fatalf("ListHBaseServices: %v", err)
	}
	if len(services) != 0 {
		t.Fatalf("expected 0 services, got %d", len(services))
	}

	// hbase_service:新增、更新、查询、删除。
	s, err := d.SaveHBaseService(ctx, HBaseService{Name: "local", ZKQuorum: "127.0.0.1:2181", ZKRoot: "/hbase"})
	if err != nil {
		t.Fatalf("SaveHBaseService insert: %v", err)
	}
	if s.ID == 0 || s.CreatedAt == "" || s.UpdatedAt == "" {
		t.Fatalf("insert did not fill id/timestamps: %+v", s)
	}

	s.Name = "local-2"
	s, err = d.SaveHBaseService(ctx, s)
	if err != nil {
		t.Fatalf("SaveHBaseService update: %v", err)
	}
	got, err := d.GetHBaseService(ctx, s.ID)
	if err != nil {
		t.Fatalf("GetHBaseService: %v", err)
	}
	if got.Name != "local-2" {
		t.Fatalf("name not updated: %+v", got)
	}

	if _, err := d.GetHBaseService(ctx, 9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := d.DeleteHBaseService(ctx, s.ID); err != nil {
		t.Fatalf("DeleteHBaseService: %v", err)
	}
	if _, err := d.GetHBaseService(ctx, s.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}

	// custom_hbase_table_info:同一列 upsert 更新 customType,不新增行。
	c1, err := d.SaveCustomTableInfo(ctx, CustomHBaseTableInfo{
		Namespace: "ns1", TableName: "t1", CF: "f1", CQ: "q1", CustomType: CustomTypeString,
	})
	if err != nil {
		t.Fatalf("SaveCustomTableInfo insert: %v", err)
	}
	c2, err := d.SaveCustomTableInfo(ctx, CustomHBaseTableInfo{
		Namespace: "ns1", TableName: "t1", CF: "f1", CQ: "q1", CustomType: CustomTypeBigEndianLong,
	})
	if err != nil {
		t.Fatalf("SaveCustomTableInfo upsert: %v", err)
	}
	if c2.ID != c1.ID || c2.CustomType != CustomTypeBigEndianLong {
		t.Fatalf("upsert mismatch: %+v vs %+v", c1, c2)
	}

	cols, err := d.ListCustomTableInfosByTable(ctx, "ns1", "t1")
	if err != nil {
		t.Fatalf("ListCustomTableInfosByTable: %v", err)
	}
	if len(cols) != 1 || cols[0].CustomType != CustomTypeBigEndianLong {
		t.Fatalf("unexpected columns: %+v", cols)
	}

	if err := d.DeleteCustomTableInfo(ctx, c1.ID); err != nil {
		t.Fatalf("DeleteCustomTableInfo: %v", err)
	}
	all, err := d.ListCustomTableInfos(ctx)
	if err != nil {
		t.Fatalf("ListCustomTableInfos: %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("expected 0 custom infos, got %d", len(all))
	}

	// 迁移幂等:关闭后再打开同一文件,不重复执行脚本,数据仍在。
	if _, err := d.SaveHBaseService(ctx, HBaseService{Name: "persist", ZKQuorum: "127.0.0.1:2181", ZKRoot: "/hbase"}); err != nil {
		t.Fatalf("SaveHBaseService: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	d2, err := OpenFile(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer d2.Close()
	list, err := d2.ListHBaseServices(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "persist" {
		t.Fatalf("after reopen: err=%v list=%+v", err, list)
	}
}
