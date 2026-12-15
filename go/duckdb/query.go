//ff:type feature=duckdb type=model
//ff:what Query — 파일을 읽는 정적 SQL의 이름과 결과 열 계약
package duckdb

// Query describes one trusted, application-defined SELECT. Its first
// parameter is the file, followed by positional filter values. Columns
// maps each output alias to its DuckDB type, including on empty results.
type Query struct {
	Name    string
	SQL     string
	Columns map[string]string
}
