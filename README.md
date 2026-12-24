# tangmodel

[![version](https://img.shields.io/badge/version-v1.0.2-blue)](https://github.com/tangine/tangmodel/releases)

TANGDOWN 업무에 세션, 캐시와 파일 저장소를 연결하는 Go 라이브러리다. 호스트가 저장소 구현을 주입한다.

## 설치와 확인

Go 1.27.5 기준이다. [go.mod](go/go.mod)의 상대 경로를 유지하도록 같은 상위 폴더에서 다음 명령을 실행한다.

```sh
git clone https://github.com/tangine/tangine.git
git clone https://github.com/tangine/tangstd.git
git clone https://github.com/tangine/tangmodel.git
cd tangmodel/go
GOWORK=off go test ./pkg/session -run '^Test(MemorySession_SetGetDelete)$'
```

Go에서 가져올 때는 `github.com/tangine/tangmodel/go/pkg/session`처럼 패키지까지 지정한다. 다른 프로젝트에서 로컬 판본을 사용할 때는 호스트의 Go 워크스페이스에 각 저장소의 `go` 디렉터리를 등록한다. 예제 문서의 `tangstd/…`는 TANGDOWN 참조 이름이다.

## 패키지

- [session](go/pkg/session/README.md)과 [cache](go/pkg/cache/README.md)는 만료 시간이 있는 값을 다룬다.
- [file](go/pkg/file/README.md)은 로컬 또는 S3 파일을 읽고 쓴다. `Records`의 결과는 한 번만 순회할 수 있다.
- [storage](go/pkg/storage/README.md)는 S3 업로드, 삭제, 서명 URL 발급에 쓰인다. 실제 S3 접근에는 호스트의 AWS 설정이 필요하다.
- [pgtypex](go/pkg/pgtypex/README.md)는 생성 코드에서 PostgreSQL 자료형을 변환한다.
- [duckdb](go/pkg/duckdb/README.md)는 CSV·TSV·JSONL 한 파일을 SQL로 집계하는 선택 모듈이다. 별도의 go.mod를 사용하므로 상위 모듈의 테스트 범위에서 빠진다. CGO와 C++ 런타임이 필요하며 Linux에서 검증했다. Windows는 지원하지 않는다.

## 사용 예

[임시 글 저장과 조회](tangdown/modeldemo/Session.tangdown.md)를 실행하려면 호스트 시작 시 Go에서 `session.Init(session.NewMemorySession())`을 호출한다. 인증된 사용자마다 고유 키를 부여한다. 아래 업무는 900초간 글을 보관한다. 프로세스가 종료되면 메모리 데이터가 사라진다.

```markdown
1. {key: 맥락["key"], value: 맥락["draft"], ttl: 900} 로 `session`.`Set` 한다
2. {key: 맥락["key"]} 로 `session`.`Get` 해서 {found: 맥락["found"], value: 맥락["draft"]} 에 쓴다
```

`found`를 확인하면 비어 있는 글과 만료된 키를 구별할 수 있다.

## 기여자

[박준우](https://github.com/park-jun-woo)가 설계와 개발을 주도하고, [OpenAI Codex](https://github.com/codex)가 구현과 문서 작성에 참여했다.

## 라이선스

[MIT](LICENSE)로 배포한다. 출처와 의존성 고지는 [NOTICE](NOTICE)에 정리했다.
