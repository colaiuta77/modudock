# SDD ledger — plan: docs/jazzradio/implementation-plan.md

기준 HEAD f7ca217. 사용자가 권장안 실행을 승인했다. 기존 로컬 checkout/브랜치를 유지한다.

| 사전 점검 | 생산/소비 계약 | 판단 |
|---|---|---|
| Task 1 자체 | Go radio JSON → 인증 코어 data → 원본 엔진 | 원본 success/stations/now_playing 계약을 유지하므로 일치 |
| Task 1 스트림 | 고정 station ID → 인증 중계 → iOS PCM | JSON 프로세스에 오디오를 싣지 않으며 코어 중계로 분리 |
| Task 1 앱 수명주기 | 메뉴 전환 지속 / 로그아웃 정리 | 별도 상황으로 테스트해 충돌 방지 |

Ruling: 사용자 '진행해'를 승인한 설계의 로컬 실행 요청으로 처리한다. 추가 방식 선택 질문 없이 통합 작업과 독립 검토를 진행한다.
