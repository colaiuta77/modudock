# Jazz Radio Task 1 독립 검토

## 범위와 판정

검토 기준은 `e1e2da7..d91b805`이다. `implementation-plan.md` Task 1, `docs/jazzradio/plan.md`, 루트 `plan.md`를 기준으로 구현 보고서의 주장을 코드와 대조했다. 소스 변경과 Git 변경은 하지 않았으며 이 보고서만 작성했다. 단일 코어를 사용하는 소규모 개인 NAS 설치와 서버당 최대 8개 중계 연결을 전제로 판단했다.

이 변경은 원본 Jazz Radio 1.8.1 엔진을 재사용하고 Go 단건 플러그인의 방송국·메타데이터 응답 및 인증된 오디오 중계를 연결한다. 로컬 배포에는 코어·플러그인·라이선스·대응 소스가 함께 포함된다.

- Spec compliance. 핵심 요구사항은 충족한다. 아래 정적 자산 경로의 경미한 계약 누락 1건을 제외하면 요구사항과 일치한다.
- Task quality. 출시를 막을 치명적·중요한 결함은 확인하지 못했다. 경미한 자산 경로 가드 보완을 권장한다.
- Critical 0건, Important 0건, Minor 1건이다.

## Minor

### 1. 인코딩된 슬래시가 정적 자산의 인증·활성 상태 가드를 우회한다.

위치. `internal/core/jazzradio.go:23`, 연결 코드 `internal/core/server.go:200`, `internal/web/web.go:36`이다.

문제. 새 가드는 `GET /jazzradio/{asset...}` 패턴에만 있다. Go ServeMux는 escaped path를 세그먼트별로 해석하므로 `/jazzradio%2fstyle.css`는 이 패턴에 매칭되지 않고 `/` 기본 처리기로 간다. 기본 처리기는 디코딩된 `r.URL.Path`로 `jazzradio/style.css`를 찾아 제공한다. 같은 방식으로 `/jazzradio%2fvendor/mpg123-decoder.min.js`도 인증 및 활성 플러그인 확인 없이 정적 파일로 제공될 수 있다. 따라서 계획의 모든 라디오 경로는 활성 플러그인을 요구한다는 조건이 완전히 적용되지는 않는다.

영향. 공개 가능한 JS/CSS/decoder 자산에 한정된 경계 불일치다. 이 경로로 계정·메타데이터·오디오 중계가 노출되는 것은 아니며, 비활성화된 플러그인의 재생을 가능하게 한다는 주장은 하지 않는다. 따라서 경미한 문제로 분류했다.

최소 보완. 기본 정적 파일 처리기에서 디코딩·정규화된 `jazzradio/` 경로를 제공하지 않게 하고, 정상 `/jazzradio/` 요청은 기존 인증 라우트에서만 처리한다. 인코딩된 슬래시 요청에 대해 비로그인·플러그인 비활성 상태 모두 파일이 반환되지 않는 회귀 테스트를 추가한다.

근거 한계. 이 사례는 변경 코드와 로컬 Go 표준 라이브러리의 `ServeMux.findHandler`, `routingNode.matchPath`, `firstSegment`를 대조한 정적 추적이다. 검토 시 부모의 임시 서버가 종료된 상태여서 실제 HTTP 응답은 재현하지 않았다.

## Spec compliance 근거

- 원본 고정 커밋과 v1.8.1 출처를 `third_party/jazzradio/PROVENANCE.md` 및 실행 자산 `SOURCE.md`에 남겼다. 제공된 원본→실행 엔진 delta는 API 경로, 사용자별 저장 키, mount/destroy와 취소 처리에 제한된다. 8종 모드·LP·PCM 엔진 자체를 다시 구현하지 않았다. 원본 index/PCM probe/decoder/라이선스의 동일 해시도 검토 패키지에 포함되어 있다.
- `plugins/jazzradio/main.go`는 단건 JSON 표준 입력을 크기 제한하고 protocol/resource/method/station을 검증한다. 기존 코어의 resource 프로토콜과 같은 result envelope를 반환한다. 상주 Python·Redis·Celery·별도 daemon은 추가하지 않았다. 보존된 Python 파일은 대응 원본 소스다.
- `internal/core/jazzradio.go`는 기존 viewer 및 `plugins:read` 인증을 사용하고, 메타데이터·중계·decoder·PCM 진단에서 활성 플러그인을 확인한다. 원본 일반 station 응답과 현재 곡 조회를 연결한다.
- `internal/jazzradio/network.go`는 고정 방송국 URL만 코드에서 선택한다. redirect의 HTTPS/host/port를 제한하고 모든 DNS 결과를 공인 IP로 검증한 뒤 검증한 IP에 직접 연결한다. 프록시 환경은 사용하지 않는다. 요청 쿠키나 인증 헤더를 방송국으로 전달하지 않는다.
- 중계는 8개 슬롯, 읽기·쓰기 시간 제한 및 request context 취소를 사용한다. 1초 주기 인증·플러그인 상태 재확인으로 세션·토큰 폐기와 비활성화 후 연결을 중단한다. 계정 역할 변경은 기존 사용자 변경 코드에서 credential을 폐기한다.
- 메뉴 전환은 워크스페이스를 숨기며 엔진을 유지한다. 사용자 변경·로그아웃으로 unmount되거나 플러그인이 비활성화되면 destroy한다. 초기 HTML·station fetch 취소, decoder 로딩 취소, metadata·PCM 취소, 이벤트·observer·타이머·오디오 정리를 추적했다. 새로고침 자동재생은 하지 않는다.
- 메타데이터는 4초 조회 제한과 8초 캐시, 120초 stale 값을 사용한다. 앨범은 3초 제한과 성공/실패 캐시를 사용하며 방송 재생과 별도 요청이다. station별 잠금과 앨범 캐시 잠금을 분리해 다른 방송국의 느린 앨범 요청을 기다리지 않는다.
- 로컬 패키저는 비어 있지 않은 출력 폴더를 거절한다. 임시 빌드 폴더만 정리하고 기존 sale 패키저는 바꾸지 않는다. 3개 플랫폼 ZIP과 코어, manifest digest, 소스 ZIP, 라이선스·고지·체크섬·DSM 안내를 만든다. 설치 문서는 실제 경로 확인, 서비스 중지, 기존 코어/config/data 백업, 같은 OS 계정 사용, 로컬 archive 설치, 실패 시 복구를 안내한다.
- 인증/MFA/오늘의 세일 구현은 변경하지 않았고 App 연결은 Jazz Radio 작업 공간 추가에 제한된다. NAS 업로드나 GitHub 게시 작업은 없다.

## Task quality 및 검증 근거

검토 과정에서 제공된 `.tools/jazzradio-task-review-d91b805.txt`의 commit/stat/code diff, 생성기, 원본 대비 엔진·CSS delta와 자산 해시를 읽었다. 구체적인 위험을 판단할 때 App 인증·이벤트 갱신, 코어 인증·resource runner, 정적 파일 처리기, PCM/metadata/destroy call site를 추가로 확인했다. `git rev-parse HEAD`는 `d91b805f2c5923b9f6ac964b7dc50b4998ecf5e1`이었다. 시작 시 `git status --short`의 유일한 변경은 부모 관리 `docs/jazzradio/progress.md`였으며 건드리지 않았다.

자동 테스트는 중복 실행하지 않았다. 다음 실행 결과는 이 검토자가 직접 재실행한 결과가 아니라 구현 보고서 및 부모가 독립 재실행해 전달한 증거다.

- 부모 재실행. `go test ./...` 통과, `npm --prefix frontend test` 통과, 11 files / 82 tests다.
- 구현 보고서. `npm --prefix frontend run build`, `node scripts/test-jazzradio-theme.mjs`, 실제 MP3 fixture를 사용한 `node scripts/test-jazzradio.mjs` 5개 suite가 통과했다. 해당 테스트가 실제 배포 엔진을 scratch에서 사용하며 API/global 경로만 치환하는 코드를 확인했다.
- 부모 브라우저 검증. `docs/jazzradio/browser-verification.md`는 3개 방송국 실제 재생, 8모드·LP·mini·재진입·모바일 접기·양쪽 테마·로그아웃 audio/float 0개, 실제 Swiss PCM probe를 기록한다. 최종 확정 Windows SHA-256 `7b0417b8338c4fdef63c69fe86f4725eee9ae76c177c99c4c7bedc8dcc07ed03` 실행본에서 Jazz24 실제 재생·앨범·live 분석·Context running과 console error/warn 없음도 부모가 재확인했다.
- 패키지 검증은 부모의 SHA256SUMS 12개 대조, 구현 보고서의 manifest digest 3개·Linux ELF·소스 ZIP entry·격리 Windows 설치 증거를 참고했다. 패키저 구현을 검토했으나 이 검토에서 패키지를 다시 만들거나 설치하지 않았다.

## Cannot verify

- iPhone/iPad 실기기의 실제 오디오 출력, 무음 스위치·잠금 화면·백그라운드 정책이다. 실제 MP3/WASM을 쓰는 자동화 경로가 물리 기기 검증을 대신하지 않는다.
- Linux amd64/arm64 및 DSM의 실제 실행·서비스 중지/재시작·권한·복원이다. 교차 빌드·ELF 확인과 Windows 격리 설치만 전달받았다.
- 장시간 외부 방송·공급자 DNS/redirect 변경 상황이다. 검토 시 현재 방송 주소를 별도 조회하거나 장시간 청취하지 않았다.
- 인코딩된 슬래시 자산 경로의 실제 HTTP 응답 재현이다. 위 Minor는 코드 추적에 근거한다.

## Declined to judge

- 요청 범위 밖인 기존 계정/MFA/오늘의 세일 전체의 새로운 보안 감사와 전면 재설계는 판단하지 않았다. 변경으로 연결되는 인증·폐기·UI 경계와 부모 회귀 결과만 확인했다.
- 원본 고정 버전 자체의 UX·애니메이션 취향이나 엔진 전면 React 재작성 필요성은 판단하지 않았다. 원본 보존과 최소 어댑터가 이번 요구사항이다.
- 방송 음원의 재송신 권리, 원본 AGPL의 법률적 적합성 최종 판단은 하지 않았다. 출처·라이선스·제3자 고지·대응 소스 제공 경로의 보존만 확인했다.
- NAS/GitHub 원격 배포·운영 계정 및 운영 데이터 상태는 판단하지도 접근하지도 않았다.

결론. Spec은 경미한 정적 자산 가드 누락 1건을 제외하고 충족하며, Task quality에서 출시를 막을 중요한 결함은 확인하지 못했다. 소스 수정·테스트 재실행·운영 적용은 이 검토에서 수행하지 않았다.
