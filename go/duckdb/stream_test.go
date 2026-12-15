//ff:func feature=duckdb type=util control=sequence
//ff:what TestStream — 지연 조회, 행 순서, 재사용 금지, 오류와 취소 전달을 확인한다
package duckdb

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestStream(t *testing.T) {
	root := t.TempDir()
	q := Query{Name: "IDs", SQL: "SELECT id FROM read_csv(?,header=true,columns={'id':'BIGINT'}) ORDER BY id", Columns: map[string]string{"id": "BIGINT"}}
	stream := q.Stream(root, "a.csv")
	if err := os.WriteFile(filepath.Join(root, "a.csv"), []byte("id\n2\n1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var ids []int64
	collect := func(row any) error { ids = append(ids, row.(map[string]any)["id"].(int64)); return nil }
	if err := stream(context.Background(), collect); err != nil || !reflect.DeepEqual(ids, []int64{1, 2}) {
		t.Fatalf("%v: %v", ids, err)
	}
	if err := stream(context.Background(), collect); err == nil {
		t.Fatal("stream consumed twice")
	}
	stop := errors.New("stop")
	if err := q.Stream(root, "a.csv")(context.Background(), func(any) error { return stop }); !errors.Is(err, stop) {
		t.Fatalf("callback error: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	count := 0
	err := q.Stream(root, "a.csv")(ctx, func(any) error { count++; cancel(); return nil })
	if !errors.Is(err, context.Canceled) || count != 1 {
		t.Fatalf("cancelled at %d: %v", count, err)
	}
	if _, err := q.One(ctx, root, "missing.csv"); !errors.Is(err, context.Canceled) {
		t.Fatalf("already cancelled: %v", err)
	}
	timed, done := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer done()
	q.SQL = "SELECT sum(sin(i))::BIGINT AS id FROM range(1000000000) x(i) WHERE ? IS NOT NULL"
	if _, err := q.One(timed, root, "a.csv"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("running query: %v", err)
	}
}
