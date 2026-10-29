# SDD ledger — plan: docs/jazzradio/implementation-plan.md

기준 HEAD f7ca217. 사용자가 권장안 실행을 승인했다. 기존 로컬 checkout/브랜치를 유지한다.

| 사전 점검 | 생산/소비 계약 | 판단 |
|---|---|---|
| Task 1 자체 | Go radio JSON → 인증 코어 data → 원본 엔진 | 원본 success/stations/now_playing 계약을 유지하므로 일치 |
| Task 1 스트림 | 고정 station ID → 인증 중계 → iOS PCM | JSON 프로세스에 오디오를 싣지 않으며 코어 중계로 분리 |
| Task 1 앱 수명주기 | 메뉴 전환 지속 / 로그아웃 정리 | 별도 상황으로 테스트해 충돌 방지 |

Ruling: 사용자 '진행해'를 승인한 설계의 로컬 실행 요청으로 처리한다. 추가 방식 선택 질문 없이 통합 작업과 독립 검토를 진행한다.

## 2026-10-29 재개 기록

Task 1 구현 기준은 e1e2da7이다. 서버 구현 38e9ab9, 프론트 구현 6a6f521을 확인했다. 첫 구현자의 미완료 iOS decoder 정리와 패키징 변경은 보존하고 jazz_finish_implementation 에이전트가 이어받는다. 완료된 기능을 다시 구현하지 않는다.

부모가 초기 패키지를 격리 로컬 데이터/포트 17442에 설치했다. CUA에서 실제 RelaxingJazz 재생(readyState 4), 현재 곡·앨범 표시, 8종 모드 순환, LP 노이즈 토글, 개요 이동 후 미니 플레이어와 재생 유지를 확인했다. 밝은 테마의 어두운 시각화 배경에서 모드 라벨 대비 부족을 발견해 수정 요청했다. 새 턴에서 해당 임시 서버와 탭이 종료된 상태를 확인했으며 최종 패키지로 다시 검증한다.

Go 플러그인 실네트워크 확인은 세 방송국 모두 available=true였다. RelaxingJazz와 Jazz24는 iTunes 앨범 이미지를 반환했고 Swiss는 현재 곡 이미지 매칭 없이 곡 정보를 반환했다. 운영 데이터·NAS·GitHub 게시에는 접근하지 않았다.

## 구현 및 Task 1 검토

구현 완료 커밋은 1f526c8과 d91b805다. 전체 테스트·원본 5개 suite·패키지 검증은 implementation-report.md, 부모 재실행과 최종 체크섬 실행본의 실제 브라우저 확인은 browser-verification.md에 기록했다.

Task 1: spec 충족(경미한 자산 가드 누락 제외), quality Critical 0 / Important 0 / Minor 1. 독립 검토 기록은 task-review.md다.

Task 1: minor (deferred): 인코딩된 슬래시 정적 자산 경로가 일반 정적 처리기로 진입해 인증/활성 가드를 우회할 수 있다. 공개 JS/CSS에 한정되며 API 유출은 아니다. 최종 검토에서 실제 재현·필수 보완 여부를 판단한다.

검토자가 판단을 제외한 기존 MFA/세일 전면 감사, 원본 UX/엔진 전면 재작성, 음원 권리·라이선스 최종 법률 판단, 운영 NAS/GitHub 상태는 이번 로컬 이식의 검증 완료 주장에 포함하지 않는다.

## 최종 통합 검토와 수정 wave

최종 검토 범위 b74ce17..deb3f97. Critical 0 / Important 0 / Minor 1이며 추가 결함은 없다. 부모가 encoded slash 요청을 실제 HTTP로 재현했다(정상 401, 인코딩 200). final-review.md의 인도 전 보완 권고에 따라 기존 구현자가 정적 처리 경계의 작은 수정·회귀 테스트·재패키징을 수행한다. 기존 엔진·프론트 기능은 다시 변경하지 않는다.

Final fix wave 1: deb3f97..3046265. 1 addressed / 0 open. 단일 scoped 재검토에서 ADDRESSED, 새 결함 없음, 범위 밖 관찰 없음이다. 검증 문서 커밋은 edf30b8이다. `go test ./... -count=1` 통과, reviewed 12개 체크섬/3개 manifest ZIP digest 검증을 완료했다.

부모가 reviewed 확정본을 다시 설치해 정상 CSS 비로그인 401 / 우회 경로 404, 로그인 화면·Jazz24 실제 재생·곡 정보·live 분석·console error/warn 없음과 체크섬 12개를 확인했다. 마지막 서버/탭을 종료했다. 인도 경로는 dist/jazzradio-1.8.1-reviewed이며 이전 final/nas-upload 폴더는 인도하지 않는다. codex/go-platform 로컬 브랜치를 보존하고 원격 게시나 NAS 적용은 하지 않는다.
