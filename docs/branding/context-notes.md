# 브랜드 자산 적용 기록

- 2026-10-28. 사용자 제공 C:/Users/JSH/Documents/Codex/2026-10-28/referenced-chatgpt-conversation-this-is-an/outputs/modudock-assets를 확인했다. 가로 로고·심볼·파비콘·Apple/PWA 아이콘이 제공돼 새 이미지를 만들 필요가 없다.
- 원본 가로 로고는 자체 글자 윤곽을 포함하므로 텍스트를 대체 폰트로 다시 쓰지 않는다. 어두운 글자색 때문에 다크에서는 밝은 로고 컨테이너를 사용한다.
- UI 브랜드는 ModuDock으로 통일하고 내부 modudock-go 프로젝트명과 Go 실행파일 구조는 유지한다. 기존 계정·설정·테마 동작은 바꾸지 않는다.
- SVG/PNG/ICO는 제공된 생성 자산이므로 원본 바이트를 보존한다. manifest는 제공 구조에서 표시 이름만 ModuDock으로 통일한다.
- 새 테스트4개의 RED를 확인한 뒤 구현했다. 정적 파일 테스트는 Vitest의 HTTP import.meta.url 대신 npm test가 실행되는 frontend cwd를 기준으로 파일을 읽는다.
- 복사한 원본 자산9개는 모두 SHA-256이 일치하며 빌드 출력과도 동일하다. SVG에는 script/event handler/foreignObject/외부 href/src가 없고 그라데이션은 내부 ID만 참조한다.
- npm --prefix frontend test는9개 파일73개 테스트가 통과했다. npm --prefix frontend run build와 git diff --check도 통과했다. 정적 자산10개는 실제 HTTP200과 맞는 Content-Type으로 응답했다.
- 브라우저에서 제목 ModuDock, 가로 로고176×36, 접힌 심볼36px/사이드바64px, 모바일 상단110px 로고, 모바일 서랍 가로 로고, 로그인 로고265px를 확인했다. 이미지가 실제로 로드되고320px 화면에 가로 넘침이 없었다.
- 다크 모드에서 가로 로고의 바탕 rgb(255,255,255)를 확인했다. 제공된 색·도형·글자 윤곽을 반전하거나 다시 쓰지 않았다. 브라우저 error/warn은 없었다.
- 독립 읽기 전용 검토는 actionable finding이 없었다. 백엔드 빌드 누락503 개발 안내 제목의 기존 ModuDock Go는 백엔드 비변경 범위로 남겨 두었다. 정상 배포 UI의 제목·브랜드·푸터에는 Go가 없다.
- 증거 캡처는 .tools/branding-evidence/에 로컬 보관한다. 사용자 실제 계정·MFA·비밀번호는 변경하지 않았으며 분리된 preview-admin 검증 계정만 로그아웃했다.
- 앞서 npm ci의 Lightning CSS 파일 잠금이 있었으므로 검증 후 이 작업의 Vite/API 프로세스를 종료한다. GitHub push, NAS 업로드, 새 네이티브 실행파일/컨테이너 빌드는 수행하지 않았다.
