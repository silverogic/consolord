# Consolord 장비 에셋 엔진 P1 구현 메모

기준: `docs/EQUIPMENT_ASSET_ENGINE_PLAN.md` §3/§4 P1-1~P1-5.
베이스: `main a357e8a` (equip-p0 포함).

## 구현 요약

- **P1-1 레이어드 생성기 v1**: `internal/gfx/gear_mask.go`가 논리 64×80 셀 마스크에 region(`torso/sleeve/cuff/collar/glove/leg/boot/sole/cape/pack/bib/strap/belt/hem/stole/shoulder`)과 정규화 `(u,t)`를 기록하고, `gear_shading.go`가 방향별 조명(DirDown/DirRight/DirUp 구분)·주름(`drape/pleat/horizontal_creases`)·AO·deep/shadow/mid/highlight/specular 다단 톤·1논리셀 `ColSpriteInk` 내곽 외곽선을 적용한다. `RenderEquippedBodyCPU`의 실루엣 외곽선도 순수 #000 대신 `ColSpriteInk`으로 통일했다(베이스 바디 전용 `baseFrameForSpec`은 기존 #000 유지).
- **P1-2 재질/트림/패턴**: `gear_material.go`가 cloth weave(plain/twill/herringbone/quilted), leather grain, chainmail ring, steel/iron 대각 sheen+specular, brass/gold glint, wood grain, wear(faded/stained/patched/frayed)를 결정론적 해시로 렌더한다. `gear_trim.go`가 collar/cuff/hem/belt/buckle/rivets/buttons/lacing/bib/straps/stole/pockets와 pattern(stripe/checker/trim_bands/embroidery/rivets/chainmail/lacing/bib/straps/stole), emblem(lion/cross/anchor/sheaf/star/book), back_detail(lacing/tabard/split/cape)을 처리한다.
- **P1-3 방향/체형/해상도**: 신발 밑창을 `Sockets.FootY(155)` 논리 행에 모든 체형에서 고정(넓은 체형 72px 底 클리핑 제거). `gear_pipeline.go` QA에 `material_missing`, `direction_too_similar`(top/full_body down↔up <20% & back_detail 없음) 검사를 추가했고, 레이어별 팔레트/프린지/순수검정/반투명/32색 예산 검사를 유지한다.
- **P1-4 레시피 업그레이드**: 기존 23개 + NPC P0(`tavern_overalls`, `bishop_robe`, `smith_apron`, `miller_tunic`, `commoner_boots`, `bishop_boots/gloves`, `captain_coat`, `guard_uniform` 포함 총 32개)에 material/weave/pattern/folds/wear/trims/emblem/back_detail을 선언했다. 토큰 램프 값은 P0와 동일하게 유지해 기존 토큰 계약 테스트와 `tavern_overalls`/`bishop_robe` 시각 정체성을 보존한다. `guard_uniform`은 binding 추가.
- **P1-5 previewproof**: `cmd/previewproof/gear_cases.go`가 class/item/motion/npc 4방향 + bald 검증 케이스(총 101)를 생성하고, gear 프리셋에 `viewport_gear_npc_sheet.png`(NPC P0 + bald 240px 시트)를 추가했다. `cmd/previewproof/README.md` 갱신.

## 골든/카탈로그

- 레시피 32개 × 4체형 × 3방향 = **384 레이어**.
- 컨택트 시트 5장(`gear_directions`, `gear_bodytypes`, `gear_bald_verify`, `gear_npc_p0_bald`, `gear_materials`) + `catalog.json` + `catalog.md`.
- `testdata/gear_manifest.sha256`: **391줄**(384 레이어 + 5 시트 + 2 카탈로그). `go run ./cmd/generate-gear -update-golden`로 의도적으로 갱신.
- P0 대비 추가 산출물: `sheets/gear_materials.png`, `guard_uniform` 레시피/바인딩.

## 알려진 범위 밖 / 후속(P2+)

- 변형(`guard_uniform` 도시 4종)은 YAML에 선언만 되어 있고 런타임 렌더 매트릭스/변형 시트는 P2 범위.
- 레거시 outfit PNG 8종 제거, 아이콘, CI 워크플로 게이트는 P2 범위.
- `viewportproof` 240/400px는 기존 `scale 5` nearest 경로를 유지(비정수 2.5× 제거 옵션 A는 후속 판단).
