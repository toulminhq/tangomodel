# DuckDB SQL Model

`github.com/tangine/tangmodel/go/pkg/duckdb`는 로컬 CSV·TSV·JSONL 한 파일에 대해 이름이 있는 SELECT를 실행한다. 공급사별 건수처럼 집계가 필요하면 이 모듈을 선택한다. 원본 순서나 구간만 필요할 때는 [file.Records](../file/README.md)를 사용할 수 있다.

## 모듈 선택

`tangmodel/go`와 별도 Go 모듈이다. DuckDB를 사용하는 앱의 `go.mod`에만 추가한다. 로컬 체크아웃을 사용하는 앱에서는 아래 명령으로 연결한다.

```sh
go mod edit -replace=github.com/tangine/tangmodel/go/pkg/duckdb=/path/to/tangmodel/go/pkg/duckdb
go mod edit -require=github.com/tangine/tangmodel/go/pkg/duckdb@v0.0.0
```

코드에서 모듈을 가져온 뒤 `go mod tidy`를 실행한다. 드라이버는 CGO와 C++ 런타임이 필요하다. Linux의 `/proc/self/fd`에서 검증했다. macOS의 `/dev/fd` 경로는 미검증이며 Windows는 지원하지 않는다.

## 이름 있는 쿼리

```go
import "github.com/tangine/tangmodel/go/pkg/duckdb"

var supplierCounts = duckdb.Query{
    Name: "SupplierCounts",
    SQL: `SELECT supplier, count(*) AS total
          FROM read_csv(?, delim='\t', header=true, nullstr='NULL',
                        columns={'id':'BIGINT','supplier':'BIGINT'})
          WHERE id > ?
          GROUP BY supplier
          ORDER BY supplier NULLS LAST`,
    Columns: map[string]string{"supplier": "BIGINT", "total": "BIGINT"},
}
```

위 쿼리에서 CSV는 `delim=','`를 사용한다. JSONL은 FROM 뒤에 `read_ndjson(?, columns={'id':'BIGINT','supplier':'BIGINT'})`을 지정한다. DuckDB가 돌려주는 실제 열 이름과 자료형을 `Columns`에서 지정한다. 빈 결과도 열 수·이름·형을 검사한다. 동일한 이름이 여럿이면 별칭을 붙인다. SQL NULL은 Go의 `nil`로 보존한다.

첫 번째 위치 인자는 모델이 파일에 바인딩한다. 그 뒤의 인자는 호출 순서대로 바인딩한다. 아래에서 `after`는 두 번째 물음표에 해당한다.

```go
rows, err := supplierCounts.Many(ctx, root, "products.tsv", after)
```

| 호출 | 결과 |
|---|---|
| `One(ctx, root, key, args...)` | `map[string]any` 한 행. 없으면 `errors.Is(err, sql.ErrNoRows)`가 참이며 두 행 이상도 오류다. |
| `Many(ctx, root, key, args...)` | `[]map[string]any` 목록. 일치하는 행이 없으면 빈 슬라이스다. |
| `Stream(root, key, args...)` | TANGDOWN Each가 소비하는 `func(context.Context, func(any) error) error`를 반환한다. |

TANGDOWN에서 호출하는 프로젝트의 모델 함수는 조회 결과를 맥락에 쓴다. 아래 코드는 미리 구성한 `root`를 사용한다. 파일 경로와 필터만 업무에서 받는다.

```go
func SupplierCounts(ctx tangine.Context, backing tangine.Backing) error {
    key, err := tangine.Arg[string](ctx, backing, "key")
    if err != nil {
        return err
    }
    after, err := tangine.Arg[int64](ctx, backing, "after")
    if err != nil {
        return err
    }
    return backing.Set(ctx, "result", supplierCounts.Stream(root, key, after))
}
```

`Stream`은 처음 소비할 때 파일을 한 번 열고 행마다 독립된 맵을 전달한다. 두 번째 소비는 거부하며 콜백 오류와 컨텍스트 취소를 호출자에게 전달한다. 순서가 필요하면 SQL에 ORDER BY를 포함한다. DuckDB가 결과를 내부에서 구체화할 수 있어 이 방식도 고정 메모리를 보장하지 않는다.

## 실행 경계

- 쿼리와 결과 계약은 애플리케이션에 고정한다. HTTP·CLI 입력으로 SQL이나 루트를 받지 않는다. 이 모듈은 임의의 SQL을 실행하는 격리 환경을 제공하지 않는다.
- 루트 내 상대 키를 `os.Root`로 열고 일반 파일인지 확인한다. 글롭, 절대 경로, 루트 외부를 향하는 심볼릭 링크를 거부한다. 열린 파일 디스크립터만 DuckDB에 허용하고 다른 외부 접근과 자동 확장 설치를 막는다.
- 각 조회는 별도 메모리 DB를 사용한다. DuckDB의 설정은 스레드 4개와 메모리 128MB이다. 프로세스 전체 RSS는 이보다 커질 수 있다. 여러 파일을 동시에 바인딩하거나 변경 쿼리를 실행하는 기능은 제공하지 않는다.

## 검증

`tangmodel/go/pkg/duckdb`에서 독립적으로 실행한다.

```sh
ulimit -v 8000000
GOWORK=off GOMAXPROCS=4 MALLOC_ARENA_MAX=1 timeout 180 go test ./...
```
