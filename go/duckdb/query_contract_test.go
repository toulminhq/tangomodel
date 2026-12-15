//ff:func feature=duckdb type=util control=sequence
//ff:what TestQueryContract — 빈 결과의 열 이름과 타입, 매개변수 개수, 잘못된 SQL과 입력을 거부한다
package duckdb

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestQueryContract(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "input.csv"), []byte("id\n12\n"), 0600); err != nil {
		t.Fatal(err)
	}
	q := Query{Name: "IDs", SQL: "SELECT id FROM read_csv(?,header=true,columns={'id':'BIGINT'}) WHERE id>?", Columns: map[string]string{"id": "BIGINT"}}
	if _, err := q.Many(ctx, root, "input.csv"); err == nil {
		t.Fatal("missing filter argument")
	}
	if _, err := q.Many(ctx, root, "input.csv", 0, 0); err == nil {
		t.Fatal("extra filter argument")
	}
	q.Columns = map[string]string{"id": "VARCHAR"}
	if _, err := q.Many(ctx, root, "input.csv", 100); err == nil {
		t.Fatal("type mismatch on empty rows")
	}
	q.Columns = map[string]string{"wrong": "BIGINT"}
	if _, err := q.Many(ctx, root, "input.csv", 100); err == nil {
		t.Fatal("name mismatch on empty rows")
	}
	q.Columns = map[string]string{"id": "BIGINT"}
	if err := os.WriteFile(filepath.Join(root, "input.csv"), []byte("id\ninvalid\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Many(ctx, root, "input.csv", 0); err == nil {
		t.Fatal("bad input")
	}
	q.SQL = "SELECT 1; SELECT 1::BIGINT AS id WHERE ? IS NOT NULL"
	if _, err := q.Many(ctx, root, "input.csv"); err == nil {
		t.Fatal("multiple statements accepted")
	}
	q.SQL = "CREATE TEMP TABLE x AS SELECT ? AS id"
	if _, err := q.Many(ctx, root, "input.csv"); err == nil {
		t.Fatal("write accepted")
	}
}
