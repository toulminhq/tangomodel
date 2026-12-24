//ff:func feature=duckdb type=util control=iteration dimension=1
//ff:what scanRows — 결과 행을 순서대로 전달하며 NULL과 하위 업무 오류를 보존한다
package duckdb

import (
	"context"
	"database/sql"
)

func scanRows(ctx context.Context, rows *sql.Rows, columns map[string]string, yield func(map[string]any) error) error {
	types, err := rows.ColumnTypes()
	if err != nil {
		return err
	}
	if err = checkColumns(types, columns); err != nil {
		return err
	}
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		row, err := scanRow(rows, types)
		if err != nil {
			return err
		}
		if err = yield(row); err != nil {
			return err
		}
	}
	return rows.Err()
}
