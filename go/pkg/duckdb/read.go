//ff:func feature=duckdb type=engine control=sequence
//ff:what Query.read — 파일 한 개에만 접근 가능한 메모리 DB에서 쿼리를 실행한다
package duckdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

func (q Query) read(ctx context.Context, root, key string, args []any, yield func(map[string]any) error) (err error) {
	defer func() {
		if ctx.Err() != nil && !errors.Is(err, ctx.Err()) {
			err = errors.Join(ctx.Err(), err)
		}
		if err != nil {
			err = fmt.Errorf("duckdb %s: %w", q.Name, err)
		}
	}()
	if err = ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(q.Name) == "" || len(q.Columns) == 0 {
		return fmt.Errorf("missing query name or result columns")
	}
	f, err := openInput(root, key)
	if err != nil {
		return err
	}
	defer f.Close()
	db, err := sql.Open("duckdb", "?threads=4&memory_limit=128MB&autoload_known_extensions=false&autoinstall_known_extensions=false")
	if err != nil {
		return err
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	path, err := limitAccess(ctx, conn, f.Fd())
	if err != nil {
		return err
	}
	if err = conn.Raw(func(raw any) error { return checkSelect(raw, q.SQL, len(args)+1) }); err != nil {
		return err
	}
	rows, err := conn.QueryContext(ctx, q.SQL, append([]any{path}, args...)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	return scanRows(ctx, rows, q.Columns, yield)
}
