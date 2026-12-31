# Consolord

> **Live, Trade, and Hunt from the Prompt.**  
> 2D ASCII 타일맵 이동 + 선술집(Tavern) + 동적 시세 무역 + 턴제 몹 사냥을 담은 중세 하이브리드 터미널 RPG

## Features

- **4 Classes**: 기사(Knight), 상인(Merchant), 궁수(Archer), 마법사(Mage) — 각 직업별 스탯 성장 및 고유 스킬
- **2D ASCII Tilemap Exploration**: `WASD` / 방향키로 마을(선술집·시장·게시판·성문)과 사냥터(몬스터·채집·보물상자)를 직접 이동
- **Tavern (선술집)**: 음식·에일 구매로 포만감/체력/기력 회복, 여관 숙박, 시세 소문 듣기, 의뢰 게시판
- **Dynamic Economy & Trade**: 4개 도시(오크헤이븐 · 아이언크래그 · 솔트포트 · 크라운홀드) 간 특산물·수요·일일 시세 변동 및 폭등 이벤트
- **Turn-based Combat**: 사냥터 몬스터 및 교역로 산적과의 턴제 전투, 전리품 드롭, 장비 착용, 레벨업
- **Hybrid Controls**: 탐험 모드(`WASD`/방향키, `E` 상호작용, 숫자 단축키) + Vim 스타일 명령어 프롬프트(`:` 키)
- **Auto i18n (`ko` / `en`)**: PC OS 로케일이 한국어이면 자동으로 한국어, 그 외 언어는 영어로 실행 (`--lang ko|en`, `CONSOLORD_LANG`, 인게임 `lang ko|en` 또는 `Ctrl+L` 전환 지원)
- **Local Save/Load**: `:save` / `:load` (`~/.consolord_save.json`)

## Quick Start

```bash
go run ./cmd/consolord
```

언어를 직접 지정해 실행하려면:

```bash
go run ./cmd/consolord --lang ko
go run ./cmd/consolord --lang en
```

단일 바이너리 빌드:

```bash
go build -o consolord ./cmd/consolord
./consolord
```

## Controls

| Mode | Keys / Commands |
| :--- | :--- |
| **Explore (2D Map)** | `WASD` / `↑↓←→` 이동, `E` / `Enter` 상호작용, `H` 사냥터/마을 전환, `M` 도시 이동, `:` 명령어 모드, `?` 도움말, `Ctrl+L` 언어 전환 |
| **Command Prompt (`:`)** | `eat <food>`, `rest`, `rumor`, `buy <item> [qty]`, `sell <item> [qty]`, `equip <gear>`, `hunt`, `town`, `travel <city>`, `lang ko\|en`, `save`, `load`, `quit` *(한글 별칭 `먹기`, `구매`, `판매`, `사냥`, `이동` 등 지원)* |
| **Tavern / Board / Travel** | 숫자키 `1-6`, `R`(숙박), `Esc`(나가기) |
| **Market** | `↑/↓` 선택, `B` 구매, `S`/`X` 판매, `E` 장비 착용, `Esc` 나가기 |
| **Combat** | `1` 공격, `2` 직업 스킬, `3` 방어, `4` 회복 아이템, `5` 도주 |

## Development & Tests

```bash
go vet ./...
go test -v ./...
```
