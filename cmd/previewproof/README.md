# `cmd/previewproof` — 인게임 5단계 뷰포트 프리뷰 & 조합 QA 자동화

한 번의 명령으로 캐릭터 조합을 **인게임 5단계 실제 표시 크기**로 Nearest-Neighbor 렌더링하고, 그리드·라벨·발바닥 기준선이 포함된 비교 프리뷰 시트 PNG와 자동 QA 리포트(JSON / Markdown)를 생성합니다.

## 인게임 5단계 뷰포트 기준

| 단계 | 용도 | 출력 크기 | 원본 렌더 스케일 |
|---|---|---|---|
| `explore_72` | 탐험 월드 | `58×72` | `scale=2` (`128×160` canonical) |
| `canonical_160` | 기준 | `128×160` | `scale=2` |
| `card_inv_240` | 카드 / 인벤토리 | `192×240` | `scale=5` (`320×400` detail) |
| `detail_320` | 확대 | `256×320` | `scale=5` |
| `creation_400` | 캐릭터 생성창 | `320×400` | `scale=5` (`320×400` detail) |

## 사용법

```powershell
# 기본 실행 (표준 프리셋, PNG 4종 + JSON/Markdown QA 리포트 생성)
go run ./cmd/previewproof -out proof/viewport-preview

# JSON 또는 Markdown만 지정 출력
go run ./cmd/previewproof -out proof/viewport-preview -qa-report=json
go run ./cmd/previewproof -out proof/viewport-preview -qa-report=md
go run ./cmd/previewproof -out proof/viewport-preview -qa-report=proof/viewport-preview/custom-qa.json

# 전체 매트릭스(4체형 × 4직업 × 4방향 + 경계 조합) 실행
go run ./cmd/previewproof -out proof/viewport-preview -preset full

# QA fail 조합 발견 시 비정상 종료 코드(2) 반환 (CI 게이트용)
go run ./cmd/previewproof -out proof/viewport-preview -fail-on-anomaly

# 장비 P2 프리셋: 6슬롯 레시피·변형(도시/등급/마모/문양)·클래스·4방향·4체형·아이템·P0 NPC + bald 검증
go run ./cmd/previewproof -out proof/gear-p2/previewproof -preset gear -fail-on-anomaly
```

## `-preset gear` 구성 (P2)

- `class`: 플레이어 4직업(기사/궁수/상인/마법사) + 바인딩된 모든 의상 레시피 착용 정면
- `dir4`: 모든 의상의 down/right/up/left 4방향 + bald 기사 4방향 검증 케이스
- `body`: balanced/compact/broad/tall 4체형 × 대표 의상(knight_plate, tavern_overalls, bishop_robe) + bald 4체형 검증 케이스
- `item`: 장비 아이템 연동(망토/가방 별칭, 신발, 무기) + 명시 변형(`guard_uniform_<city>`, `knight_plate_gold/worn/heraldic`, `tavern_overalls_worn`, `pack_<variant>`)
- `motion`: 걷기(stride0)/공격 자세의 장비 착용
- `edge`/`npc`: P0 NPC(tavern_keeper, bishop) 프리셋 + bald(머리카락·수염·머리장식 없음) down/right/up/left 검증
- 추가 산출물: `viewport_gear_npc_sheet.png` (NPC P0 프리셋 & bald 240px 시트)

## 240/400px 스케일 정책 (P2)

- 72px/160px 기준 원본은 `128×160` (`scale=2`, 논리 64×80 셀) 이며, 탐험 HUD는 정수/반정수 스케일 정책(`render_policy.go`)을 따른다.
- 240/320/400 프리뷰 단계는 단일 `320×400` 상세 소스(`RenderAvatarCPU scale=5`)에서 nearest로 표시 박스에 맞춘다. 이 2.5× 상세 소스는 P2에서 유지하며(게임 런타임 경로 불변), 진짜 1px 디테일 캔버스(옵션 B `DetailScale`)는 P3 범위로 남긴다.
- 72px↔400px 정규화 bbox/발 기준선 이탈은 `viewport_scale_inconsistency`로 경고 집계하며, `-preset gear -fail-on-anomaly` 게이트에서 fail 0을 유지한다.

## 생성 산출물

- `viewport_5stage_comparison.png`: 대표 조합별 72px / 160px / 240px / 320px / 400px 나란히 비교 시트 (체커보드 배경, 그리드, 발바닥 기준선, QA 배지 포함)
- `viewport_4dir_sheet.png`: 4방향(정면/우측/후면/좌측 반전) 240px 비교 시트
- `viewport_body_matrix.png`: 4체형(balanced/compact/broad/tall) 맨몸 및 장비 착용 240px 비교 시트
- `viewport_hair_beard_sheet.png`: 헤어와 수염 240px 비교
- `viewport_gear_npc_sheet.png`: (`-preset gear` 전용) P0 NPC(선술집 주인·주교) 프리셋/bald 4방향 240px 시트
- `qa-report.json` / `qa-report.md`: 조합별 해상도 정합, 바운딩 박스, 투명 여백(T/B/L/R), 발바닥 정렬 오차, 이상 조합 탐지(`empty_sprite`, `resolution_mismatch`, `canvas_clipping`, `tiny_silhouette`, `oversized_silhouette`, `foot_alignment_drift`, `foot_alignment_drift_72px`, `center_offset_excessive`, `viewport_scale_inconsistency`) 요약. 장비 레이어 팔레트/프린지/재질/방향 유사도 QA는 `cmd/generate-gear`가 별도로 검사한다.

## 잘림과 발 정렬 재현

`go run ./cmd/previewproof -preset full -out proof/wp2 -fail-on-anomaly`

게임의 `gfx.RenderAvatarCPU`로 렌더링한다. 불투명 픽셀이 경계에 닿으면 잘림 가능성을 경고한다. 발 위치는 장비를 포함한 실루엣의 최하단으로 추정한다. 대기 자세의 128×160 중앙값에서 4px을 초과하면 실패하며 확대 화면에는 (높이−1)/159 비율을 적용한다. 72px에서는 2px을 초과하면 실패한다. 경고만 있으면 종료 코드는 0이다.

## NPC P2 Role Roster (`-preset npc`)

- `go run ./cmd/previewproof -out proof/npc-p2 -preset npc -fail-on-anomaly`
- Renders `viewport_npc_p2_sheet.png`: 9 P2 roles (`blacksmith`, `merchant`, `priest`, `town_guard`, `villager`, `farmer`, `noble`, `fisher`, `beggar`) x 4 body types (`balanced`, `compact`, `broad`, `tall`) = 36 normal cases, plus the same 36 cases in a **BALD** cut (no hair, no headgear, no beard) per the owner verification rule.
- Rows are role-major; columns 1-4 are normal BALANCED/COMPACT/BROAD/TALL and columns 5-8 are the same four body types in BALD. Every cell uses the 240px card viewport; `qa-report.json` / `qa-report.md` contain the standard viewport QA checks.
