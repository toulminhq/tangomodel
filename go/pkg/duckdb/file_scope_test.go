//ff:func feature=duckdb type=util control=iteration dimension=1
//ff:what TestFileScope — 루트 이탈, 심볼릭 링크, 글롭, 바인딩된 두 번째 파일의 우회 접근을 거부한다
package duckdb

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFileScope(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(dir, "other.csv")
	if err := os.WriteFile(outside, []byte("id\n2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link.csv")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "input.csv"), []byte("id\n1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{".", "other.csv", "../other.csv", outside, "link.csv", "*.csv", "[i]nput.csv"} {
		f, err := openInput(root, key)
		if err == nil {
			f.Close()
			t.Fatalf("unexpected access: %q", key)
		}
	}
	q := Query{Name: "OnlyInput", SQL: "SELECT id FROM read_csv(?,header=true) UNION ALL SELECT id FROM read_csv(?,header=true)", Columns: map[string]string{"id": "BIGINT"}}
	if _, err := q.Many(context.Background(), root, "input.csv", outside); err == nil {
		t.Fatal("second file access permitted")
	}
}
