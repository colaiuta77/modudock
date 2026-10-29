# Jazz Radio 이식 작업 메모

- 2026-10-29. ModuDock Go 기준 HEAD b74ce17, codex/go-platform 브랜치, 변경 전 clean. 기존 오늘의 세일 이식 작업은 완료되어 있으며 건드리지 않는다.
- 사용자는 기능과 비주얼라이저 전부 유지, 디자인은 ModuDock에 맞춰 변경 가능, 로컬 구현을 요청했다. 원본 주소는 colaiuta77/jazzradio다.
- 초기 웹 검색 캐시는 1.6.1을 표시했으나 GitHub API 최신 main 조회로 1.8.1 및 커밋 95d5a8f07c4b399c056db53fbcb66c097998acfa를 확인했다. 캐시의 버전 표기를 기준으로 삼지 않는다.
- D:/Documents/bookoasis-plugin/jazzradio에도 1.8.1 소스와 테스트가 있다. Git 저장소는 아니며 원본 사용자 파일로 보존한다. raw Git blob 해시는 일부 다르므로 향후 GitHub 고정 커밋 소스를 기준으로 가져오고 로컬 테스트는 별도 비교한다.
- 원본은 BookOasis의 BaseMetadataProvider, category_tab, /api/media/dashboard/widgets/jazzradio/data에 의존한다. FF라고 불렸지만 해당 서버 API를 그대로 사용할 수는 없다.
- 원본 엔진은 전역 오디오·Canvas·MutationObserver를 유지하고 화면을 attach/detach한다. 이를 재사용하되 ModuDock 로그아웃과 비활성화 정리가 필요하다.
- iOS의 MP3/PCM 엔진에는 인증된 지속 스트림과 mpg123-decoder 1.0.3이 필요하다. 현재 Go 플러그인의 단건 JSON stdout 계약으로 오디오를 중계할 수 없으므로 코어 확장 승인을 질문했다.
- 이 단계에서는 분석 문서만 작성했으며 실행 소스 변경/빌드/배포는 하지 않았다.
