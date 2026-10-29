# Jazz Radio Implementation Plan

> For agentic workers: use superpowers:subagent-driven-development for the integrated implementation task and independent review.

**Goal:** 원본 v1.8.1의 모든 기능을 ModuDock Go 플러그인으로 이식하고 로컬 설치 패키지를 제공한다.
**Architecture:** Go 단건 JSON 플러그인이 방송국/곡 정보를 제공하며, 코어가 인증된 고정 방송국 오디오 중계를 담당한다. 원본 JS/Canvas/PCM 엔진을 프론트 어댑터로 연결하고 로그아웃/비활성화 때 정리한다.
**Tech Stack:** 기존 Go/React/Vite/Precision/Lucide, 원본 mpg123-decoder 1.0.3.
**Spec:** docs/jazzradio/plan.md (사용자가 2026-10-29 진행 승인).

## Global Constraints
- 원본 고정 커밋 95d5a8f07c4b399c056db53fbcb66c097998acfa의 8종 비주얼라이저/LP 노이즈/iOS PCM/미니 플레이어를 유지한다.
- Python/FF/Redis/Celery/별도 daemon을 추가하지 않는다. 기존 계정/MFA/오늘의 세일 기능은 유지한다.
- GitHub 게시·NAS 업로드·운영 계정/데이터 접근은 하지 않는다. 기존 로컬 원본은 수정하지 않는다.
- 출처·AGPL 및 decoder 제3자 고지를 보존한다. 새 소스 첫 줄에 한국어 역할 주석을 둔다. 기존 엔진의 기계적인 이식은 대규모 재작성하지 않는다.

## Review Focus
- 중계 요청의 임의 URL/사설 IP/redirect를 통한 SSRF 금지.
- 비로그인/비활성 상태와 로그아웃 뒤 오디오·연결·타이머 정리.
- 메뉴 전환 뒤 미니 플레이어 지속, 재진입 중복 엔진/이벤트 금지.
- iOS 디코더/PCM 자산 경로 및 출력/분석 동기화 보존.
- 아트워크 실패/메타데이터 지연이 재생을 막지 않음.

### Task 1: 통합 플러그인 이식 및 패키징

**Files:** plugins/jazzradio/{main.go,*_test.go,modudock.template.json,README.md}, internal/core/jazzradio.go 및 테스트, internal/core/server.go, frontend/src/JazzRadioWorkspace.tsx 및 테스트, frontend/src/Plugins.tsx/App.tsx의 최소 연결, frontend/public/jazzradio/의 원본 정적 자산, scripts/package-jazzradio/의 패키징, docs/jazzradio/.

**Interfaces:** plugin id `jazzradio`, resource `radio` GET 입력 station 선택. 원본과 같은 success/version/stations/count/now_playing JSON을 result로 반환. 코어의 인증된 `GET /api/v1/jazzradio/data`는 이 결과를 반환하고 원본의 고정 stream/decoder/pcm_test query 동작을 지원한다. 모든 경로는 활성 jazzradio 플러그인을 요구한다. 프론트 엔진의 DATA_URL을 이 경로로 연결한다. 필요 시 내부 파일 분할은 역할별로 하되 공개 계약은 유지한다.

- [ ] 원본 고정 커밋 파일을 읽고 로컬 테스트를 비교한다. 소스/자산을 별도 경로에 보존하며 원본 라이선스를 함께 가져온다.
- [ ] 원본 기능 목록과 baseline Go/프론트 테스트를 확인한다.
- [ ] 프로토콜·채널 allowlist·ICY parser·아트워크·HTTP 보안 경계 실패 테스트를 먼저 작성/실행한다.
- [ ] Go 플러그인 및 코어 중계를 구현한다. 외부 입력 URL은 받지 않으며 DNS 검증 후 연결, redirect 검증, 중계 동시 연결 제한과 취소 정리를 포함한다. 메타데이터 조회는 bounded timeout/cache를 사용한다.
- [ ] 원본 엔진을 가져와 최소 API/아이콘/수명주기 어댑터를 붙인다. Precision CSS 변수와 Lucide를 사용한다. 새로고침 자동재생은 금지하고 로그인 사용자별 저장 키를 분리한다.
- [ ] 원본의 8종 모드/FFT/입자/PCM 테스트를 이식하고, 메뉴 이동·재진입·로그아웃/비활성화·LP 노이즈·진단 링크 회귀 테스트를 작성/실행한다.
- [ ] `go test ./...`, `npm test`, 프론트 빌드, Linux amd64/arm64 코어 및 플러그인 ZIP 빌드를 수행한다. 기존 sale packager를 참고하되 동작하는 기존 패키징은 변경하지 않는다.
- [ ] NAS용 업로드 폴더에 코어/ZIP/manifest/체크섬/설치 문서를 모은다. 원격 게시하지 않는다.
- [ ] 관련 변경만 논리 단위 커밋하고 검증 결과/미검증 범위를 보고한다. 독립 검토 후 중요한 문제를 수정한다.

한 작업으로 묶은 이유는 오디오 스트리밍·프론트 엔진·단건 플러그인의 계약이 함께 작동해야 사용자가 검증할 수 있기 때문이다. 기존 코어 저장소에서 codex/go-platform 브랜치를 계속 사용하며 별도 worktree는 생성하지 않는다.
