# Consolord

## v0.25.0

기본 바디와 얼굴을 새로 그리고 캐릭터 생성·인벤토리·전투 화면에 320×400 합성을 적용했습니다. 생성 화면에서 외형 편집을 열고 B로 장비를 벗긴 모습과 착용한 모습을 비교할 수 있습니다. Q와 E로 방향을 바꾸고 Space로 대기·걷기·공격을 확인하세요.

![기본 바디와 기사 장비의 4방향 보행](docs/walk-v0.25.0.gif)

> **Live, Trade, and Hunt from the Prompt.**  
> 16-bit 유기적 픽셀 월드 · 선술집(Tavern) · 동적 시세 무역 · 턴제 몹 사냥 · 하단 터미널 프롬프트를 결합한 중세 네이티브 픽셀 RPG (Go + Ebitengine)

## Features

- **4 Classes**: 기사(Knight), 상인(Merchant), 궁수(Archer), 마법사(Mage) — 각 직업별 스탯 성장, 고유 스킬 및 고해상도 픽셀아트 원화
- **60fps 16-bit Pixel World**: 부드러운 타일 간 보간 이동·포물선 착지, 둥근 조약돌 & 16-Way 라운드 코너 오토타일링, 삼각 박공 선술집·민가·시장·우물·가로등, 밤 다중 포인트 라이트 야경
- **Tavern (선술집)**: 16-bit 선술집 실내 픽셀 씬, 음식·에일 구매로 포만감/체력/기력 회복, 여관 숙박, 시세 소문 듣기, 의뢰 게시판
- **Dynamic Economy & Trade**: 4개 도시(오크헤이븐 · 아이언크래그 · 솔트포트 · 크라운홀드) 간 특산물·수요·일일 시세 변동 및 폭등 이벤트
- **Turn-based Combat**: 9종 몬스터와의 대치 전투 화면, 타격 플래시·스킬 글로우, 전리품 드롭, 장비 착용, 레벨업
- **Medieval Procedural Audio**: 마을(도리안 왈츠 류트+플루트) · 사냥터 · 전투 3종 BGM 자동 전환 + 돌길/풀길 왼발·오른발 가죽 부츠 발소리 및 RPG 효과음 (`F8` 음소거)
- **Hybrid Controls**: `WASD`/방향키 이동 + 숫자 단축키 + 하단 터미널 명령어 프롬프트(`:` / `/` 키)
- **Auto i18n (`ko` / `en`)**: PC OS 로케일이 한국어이면 자동으로 한국어, 그 외 언어는 영어로 실행 (`--lang ko|en`, `CONSOLORD_LANG`, `Ctrl+L` 즉시 전환)

## Quick Start

```bash
go run ./cmd/consolord
```

Windows 크로스 컴파일 (Linux/macOS에서 단일 `.exe` 빌드):

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui" -o consolord-windows-amd64.exe ./cmd/consolord
```

## Controls

| Mode | Keys / Commands |
| :--- | :--- |
| **Title** | 이름 입력, `↑/↓` 또는 `1-4` 직업 선택, `Enter` 시작, `F1` 이어하기, `F2` 저장 불러오기, `Ctrl+L` 언어 전환, `F8` 음소거 |
| **Explore** | `WASD` / `↑↓←→` 이동, `E` / `Enter` 상호작용, `Tab` 풀스크린 맵, `H` 사냥터/마을 전환, `M` 도시 이동, `Esc` 메인 타이틀, `:` 명령어 모드 |
| **Seating (Tavern)** | 빈 의자 근처에서 `E` / `Enter` 앉기, 앉은 상태에서 `E` / `Enter` 또는 이동키로 일어서기 (이동·시설 상호작용 잠금, 존 전환/로드 시 자동 기립) |
| **Command Prompt (`:`)** | `eat <food>`, `rest`, `rumor`, `buy <item> [qty]`, `sell <item> [qty]`, `equip <gear>`, `hunt`, `town`, `travel <city>`, `lang ko\|en`, `mute`, `title`, `save`, `load`, `quit` *(한글 별칭 지원)* |
| **Tavern / Board / Travel** | 숫자키 `1-6`, `R`(숙박), `Esc`(나가기) |
| **Market** | `↑/↓` 선택, `B` 구매, `X` 판매, `E` 장비 착용, `Esc` 나가기 |
| **Combat** | `1` 공격, `2` 직업 스킬, `3` 방어, `4` 회복 아이템, `5` 도주 |

## Development & Tests

```bash
go test -v ./internal/...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./cmd/... ./internal/...
```
