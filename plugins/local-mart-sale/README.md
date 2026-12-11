# 오늘의 세일 — ModuDock Go

Go 코어의 전용 관리 화면과 함께 사용하는 독립 실행파일 플러그인입니다. Python, Celery, Redis가 필요 없습니다. **오프라인 플러그인 설치와 세일 화면을 포함한 새 ModuDock 바이너리도 함께 적용해야 합니다.** manifest의 GitHub URL은 배포용 식별자이며 오프라인 설치에서는 접속하지 않습니다.

## 지원 기능
- 직접 원문 작성, UTF-8/EUC-KR TXT 업로드, 50,000자 제한.
- 초안 저장, 같은 날짜 교체 게시, 수정 후 버전 증가, 게시 이력과 알림 상태.
- 기존 Android 공개 API와 FCM data 계약 유지, 플러그인 전용 sales.db.
- Linux amd64/arm64 배포와 Windows amd64 개발용 실행.

### 1.1.0 추가 기능
- **할인 품목**: 작성 화면에서 품목(품목명·정상가·할인가·단위·설명)을 직접 입력하거나, 원문 중 `품목명 | 정상가 | 할인가 | 단위 | 설명` 형식의 줄을 한 번에 가져옵니다. 저장한 품목은 공개 API의 `items`로 앱에 전달됩니다. 품목은 선택 사항이며 최대 200개입니다.
- **예약 게시**: 저장된 초안에 한국시간 예약 시각(60일 이내)을 지정하면, 코어가 1분마다 실행하는 `예약 게시 확인` 작업이 시각이 된 초안을 게시하고 알림을 보냅니다(예약 시각부터 최대 약 1분 안에 처리). 초안을 다시 저장하면 예약은 취소되므로 확인한 내용만 게시됩니다. 서버가 꺼져 있던 동안 지난 예약은 재시작 후 1분 안에 게시됩니다.
- **매장 이름 고정**: 게시할 때의 매장 이름을 글에 저장합니다. 나중에 설정의 매장 이름을 바꿔도 이미 게시한 글과 알림 제목은 바뀌지 않습니다. 1.0.0에서 게시한 글은 계속 현재 설정값을 씁니다.
- **게시글 내리기**: 게시 이력의 `내리기`로 게시 중인 글을 앱에서 숨깁니다(상태 `종료`, 표시 `내림`). 이미 보낸 푸시는 취소되지 않습니다.
- **발송 결과 불명 해제**: `수신 여부 확인 필요`·오래된 `발송 중` 상태는 앱 수신 여부를 확인한 뒤 `수신 확인됨`(발송 완료로 기록) 또는 `재발송 허용`(발송 실패로 기록해 알림 재시도 가능)으로 정리합니다. 발송 직후 2분 동안은 해제할 수 없습니다.

1.1.0은 처음 실행될 때 `sales.db`에 열 3개(`scheduled_at`, `store_name`, `withdrawn_at`)를 추가합니다. 기존 데이터는 그대로이며 1.0.0으로 되돌려도 읽을 수 있습니다. 다만 1.0.0에는 예약 실행·내리기 표시가 없으므로 되돌리기 전에 예약을 취소하세요. 플랫폼의 `data_schema_version`은 1로 유지합니다.

## NAS 네이티브 설치

기본 설치 루트 `/volume1/modudock`, 서비스 사용자 `modudock` 예시입니다. 먼저 `systemctl cat modudock`과 config.yaml의 `data_dir`을 확인하고 **본인의 실제 경로에 맞추세요.** `/tmp`는 DSM에서 noexec이므로 실행파일을 거기서 실행하지 않습니다.

업로드할 파일은 새 `modudock-linux-amd64`, `modudock.json`, `local-mart-sale-linux-amd64.zip`, `SHA256SUMS`입니다. 예시 업로드 폴더는 `/volume1/modudock/packages/local-mart-sale`입니다. 기존 config.yaml과 데이터는 교체하지 않습니다. ZIP의 체크섬과 코어 바이너리 체크섬을 로컬 출력과 대조하세요. SHA256SUMS는 3개 플랫폼을 포함하므로 NAS에 올린 ZIP만 개별 대조해도 됩니다.

root 셸에서 실행합니다. OS 계정은 기존 설치 때 생성한 계정입니다.

```bash
set -e
systemctl cat modudock
cd /volume1/modudock/packages/local-mart-sale
sha256sum modudock-linux-amd64 local-mart-sale-linux-amd64.zip modudock.json

# 서비스 중지 후 전체 데이터 백업. 공간을 먼저 확인하세요.
systemctl stop modudock
stamp=$(date +%Y%m%d-%H%M%S)
mkdir -p /volume1/modudock/backups
cp -p /volume1/modudock/bin/modudock /volume1/modudock/backups/modudock-$stamp
tar -czf /volume1/modudock/backups/data-before-sale-$stamp.tar.gz -C /volume1/modudock data config

install -m 0755 -o root -g root modudock-linux-amd64 /volume1/modudock/bin/modudock.new
/volume1/modudock/bin/modudock.new version
mv /volume1/modudock/bin/modudock.new /volume1/modudock/bin/modudock

# manifest/ZIP을 서비스 계정이 읽을 수 있어야 합니다.
chmod 0755 /volume1/modudock/packages /volume1/modudock/packages/local-mart-sale
chmod 0644 modudock.json local-mart-sale-linux-amd64.zip
su -s /bin/sh -c '/volume1/modudock/bin/modudock plugin install --config /volume1/modudock/config/config.yaml --manifest /volume1/modudock/packages/local-mart-sale/modudock.json --archive /volume1/modudock/packages/local-mart-sale/local-mart-sale-linux-amd64.zip' modudock

# 기존 게시 이력을 가져올 경우, 아래 가져오기 절차를 먼저 수행합니다.
systemctl start modudock
systemctl status modudock --no-pager
journalctl -u modudock -n 50 --no-pager
```

설치 CLI는 동작 중인 서버와 같은 데이터 디렉터리를 열면 잠금 오류로 중단합니다. 데이터 소유권을 보존하려면 **root가 아닌 서비스 계정으로 plugin install을 실행**하세요. 체크섬·ZIP 안전성·health 실패 시 기존 활성 플러그인을 바꾸지 않습니다. 새 플러그인은 활성 상태로 설치되어 사이드바에 `오늘의 세일`이 나타납니다. 브라우저를 강력 새로고침하세요.

Oracle A1은 arm64 ZIP과 `modudock-linux-arm64`를 사용합니다. 기본 경로는 바이너리 `/usr/local/bin/modudock`, 설정 `/etc/modudock/config.yaml`, 데이터 `/var/lib/modudock`입니다. Docker는 새 코어 이미지와 `/data` 볼륨을 사용하며 기존 컨테이너를 중지한 상태에서 동일 UID의 일회성 컨테이너로 `plugin install --data-dir /data ...`를 실행해야 합니다. 네이티브용 경로를 그대로 Docker에 적용하지 마세요.

## 기존 Python 게시 이력 가져오기

**새 플러그인의 화면을 열기 전**, 서비스가 중지된 상태에서 가져옵니다. 대상 `plugin-data/local-mart-sale/sales.db`가 이미 있으면 덮어쓰지 않고 거부합니다. 이미 새 글을 작성했다면 두 DB를 임의로 합치거나 삭제하지 말고 별도 마이그레이션이 필요합니다.

1. 이전 Python ModuDock의 API/worker/scheduler를 중지합니다. 기존 플러그인 데이터 볼륨에서 `local-mart-sale/sales.db`를 찾습니다. 설치마다 위치가 다르므로 고정 경로를 추측하지 않습니다.
2. 원본 `sales.db`, `sales.db-wal`, `sales.db-shm`이 존재하면 함께 보존합니다. 원본 폴더를 백업하고, 서비스 계정이 읽을 수 있는 복사본 폴더에 파일 이름을 바꾸지 않고 둡니다. 원본과 복사본 중 복사본을 import의 `--source`로 지정합니다.
3. 업로드한 플러그인 ZIP을 별도 폴더에 풉니다. 제공 패키지는 실행파일과 라이선스만 포함합니다.

```bash
cd /volume1/modudock/packages/local-mart-sale
mkdir -p import-tool
unzip local-mart-sale-linux-amd64.zip -d import-tool
chmod 0755 import-tool/local-mart-sale

# /volume1/modudock/legacy-sale/sales.db는 백업 복사본 예시입니다.
su -s /bin/sh -c '/volume1/modudock/packages/local-mart-sale/import-tool/local-mart-sale import --source /volume1/modudock/legacy-sale/sales.db --data-dir /volume1/modudock/data/plugin-data/local-mart-sale' modudock
```

가져오기는 원본을 read-only로 열고 SQLite snapshot으로 확정된 WAL 내용을 포함합니다. 기존 글 ID·날짜·상태·버전·원문·품목·발송 이력을 유지합니다. 가져오기가 끝나면 서비스를 시작하고 게시 이력/공개 API를 확인하세요. 계정·세션·플랫폼 DB는 이전 Python 버전에서 가져오지 않습니다. 매장 ID/이름/FCM 설정은 새 설정 화면에 다시 입력합니다.

## Firebase 설정

`오늘의 세일 → 매장·알림 설정`에서 기존 매장 ID, 이름, FCM 주제(예. mart-main), 서비스 계정 JSON 경로를 입력합니다. 기본은 알림 비활성입니다. JSON은 Android의 google-services.json이 아니라 Firebase 서비스 계정 개인 키 파일입니다. 예. `/volume1/modudock/secrets/firebase.json`. 파일과 상위 디렉터리는 서비스 계정만 읽도록 제한하세요. 개인 키 파일을 Git·ZIP·공개 웹 경로에 넣지 않습니다. Docker에서는 읽기 전용 마운트의 컨테이너 내부 경로를 사용합니다.

FCM HTTP v1 사용법은 [Firebase 공식 문서](https://firebase.google.com/docs/cloud-messaging/send/v1-api)를 따릅니다. 서버가 Google OAuth/FCM HTTPS에 접근할 수 있어야 합니다.

## Android API / 알림 호환

```http
GET /api/public/plugins/local-mart-sale/resources/sales/today?store_id=main
GET /api/public/plugins/local-mart-sale/resources/sales/today?store_id=main&date=2026-10-30
GET /api/public/plugins/local-mart-sale/resources/sales/batches/{sale_batch_id}
```

도메인이 기존과 같으면 앱 URL 변경이 필요 없습니다. JSON은 `id`, `store_id`, `store_name`, `sale_date`, `title`, `version`, `published_at`, `content_text`, `items`를 제공합니다. 기존 구조화 품목도 보존합니다. 초안·종료 글은 404입니다. 날짜 생략 시 한국시간 오늘입니다. 미래 날짜를 오늘 게시하면 **푸시는 지금 발송**되고 해당 날짜 조회에서만 표시됩니다. 예약 발송 기능은 아닙니다.

푸시는 `notification.title=매장 이름`, `notification.body=글 제목`, data의 `type=daily_sale_published`, `store_id`, `sale_batch_id`, 문자열 `version`, `sale_date`입니다. 전체 원문은 FCM이 아닌 공개 API에서 다시 조회합니다.

게시 작업은 대기열에서 실행합니다. 초안을 변경하면 먼저 저장해야 게시할 수 있고, 다른 탭에서 바뀐 글은 오래된 버전으로 저장하거나 게시하지 않습니다. 충돌하면 게시 이력에서 다시 엽니다. 게시 작업 종료 후 편집기도 최신 상태로 갱신합니다. 같은 날짜 새 글을 게시하면 이전 글은 종료됩니다. 수정 후 저장하면 해당 글은 초안으로 돌아가므로 다시 게시할 때까지 공개 조회에서 숨겨집니다.

발송 실패/비활성/대기 상태는 `알림 재시도`로 요청할 수 있습니다. FCM이 HTTP 429·500·503(일시 오류)을 돌려준 경우도 발송 실패로 기록되어 재시도할 수 있습니다. `발송 중 / 확인 필요` 또는 `수신 여부 확인 필요`는 전송 중 중단 가능성이 있어 자동 재발송하지 않습니다. 앱 수신 여부를 확인하세요. 정확히 한 번의 외부 푸시 전달은 보장할 수 없습니다. 초안과 설정은 로그인 권한을 요구하며 비로그인은 위 읽기 전용 경로만 사용할 수 있습니다. 공개 조회는 같은 요청을 하나의 플러그인 실행으로 합치고, 성공(200) 응답을 최대 10초 재사용합니다. 글 저장·게시·설정 변경 시 즉시 비워지며 404는 저장하지 않습니다. 실행 자리가 3초 안에 나지 않으면 `429`와 `Retry-After: 2`를 돌려주므로 앱은 이 값을 따라 재시도해야 합니다. 공개 서버는 리버스 프록시에서 요청 속도 제한을 권장합니다.

## 개발·패키지 재생성

Go 프로젝트 루트에서 실행합니다. `go`와 `node`가 PATH에 있어야 합니다.

```powershell
go test ./plugins/local-mart-sale ./scripts/package-sale
node scripts/notices.mjs
go run ./scripts/package-sale --output dist/local-mart-sale-1.1.0
```

출력 디렉터리가 비어 있지 않으면 덮어쓰지 않습니다. 새 디렉터리를 지정하세요. 패키지는 Linux amd64/arm64, Windows amd64 ZIP, 플랫폼별 SHA-256이 들어간 modudock.json과 SHA256SUMS를 만듭니다. 코어 바이너리는 별도로 `scripts/build.ps1`에서 빌드합니다. 향후 GitHub 설치를 쓰려면 별도 저장소 루트에 modudock.json, 해당 버전 Release에 ZIP을 게시해야 합니다.
