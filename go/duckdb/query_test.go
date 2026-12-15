//ff:func feature=duckdb type=util control=iteration dimension=1
//ff:what TestQuery — CSV·TSV·JSONL의 동일한 집계, NULL, 빈 목록, 단일 결과를 확인한다
package duckdb

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestQuery(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	for _, fixture := range []struct{ key, data, source string }{
		{"sample's.csv", "id,supplier\n1,A\n2,A\n3,\n4,B", "read_csv(?,header=true,delim=',',columns={'id':'BIGINT','supplier':'VARCHAR'})"},
		{"sample.tsv", "id\tsupplier\n1\tA\n2\tA\n3\t\n4\tB", "read_csv(?,header=true,delim='\\t',columns={'id':'BIGINT','supplier':'VARCHAR'})"},
		{"sample.jsonl", "{\"id\":1,\"supplier\":\"A\"}\n{\"id\":2,\"supplier\":\"A\"}\n{\"id\":3,\"supplier\":null}\n{\"id\":4,\"supplier\":\"B\"}", "read_ndjson(?,columns={'id':'BIGINT','supplier':'VARCHAR'})"},
	} {
		if err := os.WriteFile(filepath.Join(root, fixture.key), []byte(fixture.data), 0600); err != nil {
			t.Fatal(err)
		}
		q := Query{Name: "SupplierCounts", SQL: "SELECT supplier, count(*) AS total FROM " + fixture.source + " WHERE id > ? GROUP BY supplier ORDER BY supplier NULLS LAST", Columns: map[string]string{"supplier": "VARCHAR", "total": "BIGINT"}}
		want := []map[string]any{{"supplier": "A", "total": int64(2)}, {"supplier": "B", "total": int64(1)}, {"supplier": nil, "total": int64(1)}}
		got, err := q.Many(ctx, root, fixture.key, int64(0))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: got %#v: %v", fixture.key, got, err)
		}
		empty, err := q.Many(ctx, root, fixture.key, 4)
		if err != nil || empty == nil || len(empty) != 0 {
			t.Fatalf("empty result: %v %v", empty, err)
		}
		row, err := q.One(ctx, root, fixture.key, 3)
		if err != nil || !reflect.DeepEqual(row, want[1]) {
			t.Fatalf("one result: %v %v", row, err)
		}
		if _, err = q.One(ctx, root, fixture.key, 4); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("missing row: %v", err)
		}
		if _, err = q.One(ctx, root, fixture.key, 1); err == nil {
			t.Fatal("accepted multiple rows")
		}
	}
}
