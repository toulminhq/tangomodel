# 세션 저장과 조회

호스트에서 `session.Init(session.NewMemorySession())`으로 초기화한다. 인증된 사용자별로 구분한 `key`에 임시 글을 15분 보관한다. 빈 글과 만료는 `found`로 구분한다.

## tangdown:주제
- 이 문서는 `modeldemo` 의 `Session` 이다

## tangdown:참조
- `session` 는 `tangstd/session` 에서 참조한다

## tangdown:업무
- `SaveDraft` 를 한다면
  1. `key` 는 필수다
  2. `draft` 는 필수다
  3. {key: 맥락["key"], value: 맥락["draft"], ttl: 900} 로 `session`.`Set` 한다
- `LoadDraft` 를 한다면
  1. `key` 는 필수다
  2. {key: 맥락["key"]} 로 `session`.`Get` 해서 {found: 맥락["found"], value: 맥락["draft"]} 에 쓴다
