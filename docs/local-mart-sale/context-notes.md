# 오늘의 세일 이식 작업 메모

- 2026-10-29. 기준 HEAD `1ec6359`, 작업 브랜치 `codex/go-platform`, 변경 전 clean. 기존 작업 경로에서 계속한다. 기존 Python 저장소의 untracked backend/plugins, backend/plugin-data는 사용자 데이터로 취급하고 변경하지 않는다.
- 사용자가 권장안으로 바로 진행을 승인했다. 기존 앱/게시 이력 호환을 우선하며 GitHub 게시 없이 로컬 패키지를 준비한다.
- 공개 API와 전용 workspace는 Go 코어에 없으므로 이식에는 코어 업데이트도 필요하다. 무제한 외부 UI 플러그인 실행이나 일반 공개 쓰기 API는 만들지 않는다.
- 원래 128 KiB stdin/64 KiB HTTP 제한은 50,000자 한글을 수용하지 못한다. 세일 리소스 경계에서만 본문 한도를 확대하고 프로토콜은 유한한 512 KiB로 올린다.
- 알림은 exactly-once 보장이 불가능하다. 발송 전 상태를 저장해 중단/timeout 뒤 자동 중복 발송을 막고 사용자가 불명 상태를 확인하도록 한다.
- 구현 커밋. `4872f24` Go 플러그인/패키지, `61e6796` 코어 공개 API/오프라인 설치, `cec0f08` 전용 관리 화면.
- 코드 검토에서 오래된 PUT 덮어쓰기와 게시 완료 후 편집 상태 미갱신을 확인했다. 재현 테스트를 먼저 실패시킨 뒤 version/updated_at 조건부 저장과 완료 후 재조회를 적용했다. 변경 없는 저장도 비활성화해 실수로 게시를 내리지 않는다.
- 재검토에서 알림 재시도 완료 시 다른 글의 미저장 편집을 덮어쓰는 경우도 재현했다. 게시 작업에만 refreshDraftID를 저장하여 해당 글을 갱신하며, 알림 재시도는 목록만 갱신하도록 수정했다. 재검토 결과 남은 차단 문제 없음.
- 검증. `go test ./... -count=1` 전체 통과, `npm test` 10개 파일/78개 테스트 통과, `node scripts/build.mjs` 타입검사·Vite·Linux amd64 코어 빌드 통과. arm64 코어도 동일 내장 UI로 빌드했다. `go run ./scripts/package-sale --output dist/local-mart-sale-1.0.0-final` 3개 플랫폼 패키지 생성.
- `.tools/sale-preview-20261029`의 별도 테스트 DB에서 실제 Windows 바이너리 CLI로 설치했다. 실행 중 설치는 data directory already in use로 거부됨을 확인했다. 루프백 17441 UI에서 로그인·초안 저장·큐 게시·이력 반영·게시 후 버튼 비활성화·설정 필드를 확인했고 공개 today/batches API 원문도 대조했다. FCM은 비활성화했다.
- 브라우저 date fill은 DOM 값만 바꾸고 React 변경 이벤트를 전달하지 않아 날짜 키보드 입력으로 확인했다. 저장하지 않은 날짜 입력은 reload로 버렸다. 미래 날짜 선택/공개 제외는 Go 회귀 테스트에서 검증했다.
- 실제 NAS 적용, 기존 운영 DB 가져오기, Android 기기 수신, 실제 Google FCM 호출은 하지 않았다. GitHub 저장소/릴리스/푸시도 하지 않는다. 현재 브랜치를 그대로 보존한다.
- 최종 NAS 업로드 폴더는 `dist/nas-local-mart-sale-20261029`이다. 코어 amd64 실행파일, amd64 플러그인 ZIP, manifest, 세 파일의 SHA256SUMS와 설치 문서를 모았다. 검증 서버와 브라우저 탭은 종료했다. 테스트 DB는 ignored `.tools` 아래 보존했다.
