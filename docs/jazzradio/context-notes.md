# Jazz Radio 이식 작업 메모

- deb3f97 검토 후 단일 수정 wave. 일반 정적 처리기가 디코딩·정규화한 jazzradio 경로를 제공하지 않도록 차단했다. 수정 커밋 3046265. 비로그인/활성/비활성 GET·HEAD 회귀 RED→GREEN 및 Go 전체 비캐시 테스트 통과. 엔진/API/DSM README와 기존 final은 보존하고 reviewed 패키지만 새로 생성해 12개 파일·3개 ZIP 해시를 확인했다. 부모가 scoped 재검토를 맡는다.

- 2026-10-29 최종 자동 검증. Go 전체, 프론트 82개, 빌드, 원본 5 suites, 두 테마 라벨 대비를 통과했다. `dist/jazzradio-1.8.1-final`에 세 플랫폼 코어/플러그인·소스 ZIP·체크섬·DSM README를 생성했고, 12개 파일 해시/3개 manifest digest/250개 소스 entry/Linux ELF/격리 Windows 설치를 확인했다. 초기 패키지 출력은 그대로이며 부모가 최종 UI와 독립 검토를 맡는다. DSM 실제 적용과 실기기는 미검증이다.

- 2026-10-29 20:38 KST 재개. 구현 커밋과 진행 중인 iOS 종료 정리를 유지한다. 어두운 시각화 영역은 밝은 테마 foreground를 상속하면 모드 라벨 대비가 1.63:1이므로 생성기에 라벨 전용 밝은 색/불투명도를 지정한다. 실제 브라우저 양쪽 테마·3종 배경 대비 4.5:1 회귀 테스트를 추가했다. 부모가 독립 검토와 최종 UI 검증을 맡으며 progress.md는 부모 관리 파일이다.

- 2026-10-29 구현 시작. 기준 e1e2da7, 기존 codex/go-platform clean. 단일 통합 Task 1을 직접 수행하며 원본과 sale 패키징은 수정하지 않는다.
- 실행 범위는 plugins/jazzradio, 공유 internal/jazzradio 안전한 방송국/메타데이터 코드, internal/core 인증 중계, 프론트 엔진 어댑터/앱 연결, 정적 자산, scripts/package-jazzradio와 관련 테스트/문서다.
- Ruling. 단건 플러그인 프로세스에서도 8초 메타데이터/120초 stale/앨범 캐시를 유지하도록 플러그인 데이터 디렉터리에 원자적으로 캐시를 기록한다. 코어와 플러그인은 같은 고정 방송국 및 안전한 HTTP 클라이언트 코드를 공유한다.
- Ruling. 원본은 third_party/jazzradio에 고정 커밋 그대로 보존하고 실행 자산만 최소 변환한다. 리뷰와 실제 브라우저 UI 검증은 컨트롤러가 별도 수행한다. 이 작업은 하위 에이전트를 생성하지 않는다.

- 2026-10-29. ModuDock Go 기준 HEAD b74ce17, codex/go-platform 브랜치, 변경 전 clean. 기존 오늘의 세일 이식 작업은 완료되어 있으며 건드리지 않는다.
- 사용자는 기능과 비주얼라이저 전부 유지, 디자인은 ModuDock에 맞춰 변경 가능, 로컬 구현을 요청했다. 원본 주소는 colaiuta77/jazzradio다.
- 초기 웹 검색 캐시는 1.6.1을 표시했으나 GitHub API 최신 main 조회로 1.8.1 및 커밋 95d5a8f07c4b399c056db53fbcb66c097998acfa를 확인했다. 캐시의 버전 표기를 기준으로 삼지 않는다.
- D:/Documents/bookoasis-plugin/jazzradio에도 1.8.1 소스와 테스트가 있다. Git 저장소는 아니며 원본 사용자 파일로 보존한다. raw Git blob 해시는 일부 다르므로 향후 GitHub 고정 커밋 소스를 기준으로 가져오고 로컬 테스트는 별도 비교한다.
- 원본은 BookOasis의 BaseMetadataProvider, category_tab, /api/media/dashboard/widgets/jazzradio/data에 의존한다. FF라고 불렸지만 해당 서버 API를 그대로 사용할 수는 없다.
- 원본 엔진은 전역 오디오·Canvas·MutationObserver를 유지하고 화면을 attach/detach한다. 이를 재사용하되 ModuDock 로그아웃과 비활성화 정리가 필요하다.
- iOS의 MP3/PCM 엔진에는 인증된 지속 스트림과 mpg123-decoder 1.0.3이 필요하다. 현재 Go 플러그인의 단건 JSON stdout 계약으로 오디오를 중계할 수 없으므로 코어 확장 승인을 질문했다.
- 이 단계에서는 분석 문서만 작성했으며 실행 소스 변경/빌드/배포는 하지 않았다.
