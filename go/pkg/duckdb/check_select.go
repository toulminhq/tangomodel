//ff:func feature=duckdb type=util control=sequence
//ff:what checkSelect — 드라이버가 해석한 단일 SELECT와 매개변수 개수를 검사한다
package duckdb

import (
	"fmt"

	driver "github.com/duckdb/duckdb-go/v2"
)

func checkSelect(raw any, query string, count int) error {
	// Conn.Prepare rejects multiple statements without executing a prefix.
	// PrepareContext permits such prefixes in this driver.
	stmt, err := raw.(*driver.Conn).Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	kind, err := stmt.(*driver.Stmt).StatementType()
	if err != nil {
		return err
	}
	if kind != driver.STATEMENT_TYPE_SELECT {
		return fmt.Errorf("expected one SELECT")
	}
	if stmt.NumInput() != count {
		return fmt.Errorf("expected %d parameters including the file, got %d", stmt.NumInput(), count)
	}
	return nil
}
