# Blood 스프라이트/모션 웨이브 2 — 캐릭터 렌더러·모션·스프라이트 포팅

작업 브랜치: `silverogic/blood-sprites` (기준 `0abe77f`, 통합 `main 9746bae` 머지)
범위: Go `internal/gfx`의 128×160 절차적 캐릭터 파이프라인·모션 상태 머신·NPC/몬스터/문 스프라이트를 Blood로 포팅하고, Go 레퍼런스 스트립(`docs/BLOOD_PORT_SPECS/export/motion/`)과 셀 단위 패리티를 측정했다.

## 1. 구현 범위

### 1.1 캐릭터 합성 (`blood/char_core.blood`, `blood/body_pose.blood`, `blood/render_char.blood`)
- **`char_core`**: 방향(`DIR_*`), 액션(`ACT_*`), 틱 상수(60fps 기준), `Col`/`PartOffset`/`RigPose`/`MotionPose`, Go와 동일한 `round`/trunc/`fmod`/`idiv` 헬퍼, WP-7 공격 4키 테이블(`attack_motion_at`, `attack_blade_angle`, `attack_weapon_scale_at`, `attack_key_index_at_phase`, `attack_key_name`, `melee_displacement`, `combat_lunge`), 클립 평가(`eval_idle_clip`/`eval_walk_clip`/`eval_attack_clip`/`eval_talk_clip`/`eval_hurt_clip`/`eval_pull_clip`)를 포팅했다.
- **`body_pose`**: `solveBodySeated`/`solveBodyForPose`/`project`/`bend`/보행 nudge(`step_nudge`/`knee_nudge`/`arm_nudge`)와 캔버스 드로잉(`draw_rounded_limb`, `draw_organic_torso`, `draw_organic_shorts`, `draw_head`(4방향 눈·깜빡임 아틀라스), `drop_orphans`, `paint_outer_ring`)을 포팅했다. 4개 체형(`balanced`/`compact`/`broad`/`tall`)의 `CharSpec`과 소켓 계산(`apply_body_type_sockets`)도 포함한다.
- **`render_char`**:
  - `AvatarSpec` + `Appearance()` 정규화, `default_class_avatar`(knight/merchant/archer/mage/base), `npc_avatar`(로스터/프리셋/레거시 데이터 테이블 해석), `preset_avatar`.
  - `CharAssets`(헤드 아틀라스 + 지연 PNG 캐시 `AssetStore`)와 `render_avatar`(128×160 RGBA, `DirLeft` 좌우 미러), `render_avatar_target`(240→192×240, 72→58×72 nearest), `scale_nearest`, `blit_avatar_to_frame`.
  - 페이퍼돌 피팅(`fitting_offsets`), 방향별 헤드 PNG 해석(`_side`/`_down`/`_up`/기본), 착용 모드(cap/helm/hood/hair), 2px 접촉 그림자, 스킨/무기 틴트, `blit_weapon_layer`(공격 그립 추적·회전·스케일), 좌석 시 무기 숨김/이동.
  - **머리/수염/표정**: 7개 canonical 헤어(+`short_cut`/`short_brown`/`long_wave`/`curly` 별칭), 6개 수염, 4개 표정/안경을 Blood 드로잉 파이프라인으로 렌더. 픽셀 아트 셀 테이블은 Go 오라클(임시)에서 추출해 `blood/hair_art_data.blood`에 커밋했고, 렌더 시 Blood가 램프/그림자/모자 클립(브림 위 제거 + 앞머리)을 적용한다(런타임 Go 불필요).
  - **의상 근사**: `knight_plate`, `merchant_coat`, `archer_tunic`, `mage_robe`, `tavern_overalls`, `guard_uniform`, `bishop_robe`, `smith_apron`, `captain_coat` 등 클래스/도시 NPC 의상을 팔레트 레이어(몸통/소매/장갑/바지/부츠/케이프·로브/견갑/트림/장식)로 절차적 근사한다. **전체 gear recipe 파이프라인은 이번 웨이브 범위 밖이며 아래 격차에 명시**.
- **`draw_character` 공개 API** (통합용):
  ```blood
  draw_character(frame, storeless CharAssets, spec, dir, action, tick, x, y, target_h)
  draw_npc(frame, ca, NpcSpec, dir, action, tick, x, y, target_h)   // sprite_entities
  draw_monster(frame, store, species, frame_name, facing_left, x, y, target_h)
  draw_door(frame, store, style, elapsed, x, y, scale)             // 36t 전환/12프레임
  draw_door_progress(frame, store, style, open_p, x, y, scale)
  ```
  `pose_for_action(dir, action, tick, phase_shift)`가 walk(28t)·run(18t)·attack(20t)·talk(18t)·hurt(14t)·sit/stand(6t+120t)·idle(96t)의 결정론적 루프 포즈를 만든다.

### 1.2 모션 상태 머신 (`blood/motion.blood`)
- `HumanoidMotion`: Go `motion.go`와 동일한 상태/타이머/스텝/방향 전환 (`Trigger`가 dx/dy로 facing 결정), walk 14t(8 stride, 2스텝 28t), run 9t, attack 20t(4키 240/470/600/820‰, 밴드 355/535/710), sit 6t + seated 120t 영속 루프, stand 6t, talk 18t(frame="idle"), hurt 14t, pull/bow/supine 64t. `update`/`pose` 동작과 run의 IdleClip 폴백까지 레퍼런스와 동일.
- `attack_pose_at`/`attack_key_pose`, `DoorTransition`(36t, 18t 스왑, 12.96t 완전 열림, 12프레임 인덱스, 페이드 알파), `MonsterMotion`(walk 14t glide, idle 36t 2프레임, 54t AI 상수), NPC 헬퍼(`npc_phase_shift`, `npc_apply_idle_anim`(150/180/240t, hammer→attack, sit 영속), `npc_trigger_walk`, `facing_toward`).

### 1.3 스프라이트 에셋 (`blood/assets/**`, `blood/assets_gen.blood`, `blood/sprite_entities.blood`)
- 기존 142개 PNG에 **68개 PNG 추가 (총 210개, 1,514,440 B)**:
  - `blood/assets/monsters/` 18개(9종 × idle/move, 112×112) — `monsters/<id>`, `monsters/<id>_move`
  - `blood/assets/doors/` 36개(3스타일 × 12프레임, 40×52) — `doors/<style>_<00..11>` (Go `RenderHDDoorRGBA`를 임시 오라클로 베이크)
  - `blood/assets/portraits/` 10개(NPC 초상 128×128) — `portraits/npc_*`
  - `blood/assets/characters/head_atlas_{down,up,right,left}.png` 4개(56×50) — `approved.png` 기반 베이스 헤드 아틀라스
- `blood/assets/manifest.json`에 키/크기/SHA256 기록, `gen_embed_assets.mjs`로 `assets_gen.blood` 재생성. 소스 PNG는 모두 `blood/assets/`에 커밋되어 빌드/런타임에 Go가 필요 없다.
- NPC 외형 프리셋: `blood/npc_avatars_data.blood`에 12개 로스터 NPC(3/city) + 12개 프리셋 + 4개 레거시 해석 결과를 커밋(임시 Go 오라클 추출), `render_char.npc_avatar(id, preset)`가 조회한다. NPC 초상은 `sprite_entities.npc_portrait_key(preset)`로 실제 PNG 키에 매핑한다.
- 문·몬스터 드로잉 API는 실제 PNG를 사용하며, 없는 몬스터/프레임은 안전하게 폴백/무시한다.

### 1.4 증명/검증 (`blood/sprite_proof.blood`, `blood/sprite_parity.blood`, `blood/sprite_parity_data.blood`, `blood/sprite_tests.blood`)
- `blood run --release -- --proof-sprites <dir>`가 29개 스트립 PNG(레퍼런스와 동일 레이아웃/셀 크기/제목·라벨)와 `parity_selfcheck.txt`, `blood_sprites_metrics.txt`를 생성한다. `run_dir`는 222개 Go 오라클 해시(베이스 169 + 합성 53)를 자체 검증하고 실패 시 실패한다.
- `blood/sprite_tests.blood`: VM에서 빠르게 도는 6개 테스트(모션 타이밍/페이즈, sit/stand, NPC/몬스터/문 타이머, 포즈 솔버·체형·공격 키, 헤어/수염 테이블·모자 클립, 헤드기어/무기/앵커 델타, 의상 팔레트·NPC 프리셋·정규화, 에셋 키 매니페스트 210개).

## 2. 패리티 결과 (Go 레퍼런스 스트립 대비)

증명 산출물: `proof/blood-sprites/` (29 PNG, `compare/` 29개 side-by-side, `parity_vs_go_refs.json`, `parity_selfcheck.txt`, `blood_sprites_metrics.txt`).
비교 방법: 레퍼런스 시트와 Blood 시트의 셀 경계를 동일 레이아웃으로 검출해 셀별 RGBA 픽셀 일치율을 계산(임시 Go 비교 도구, 산출 JSON만 커밋).

### 2.1 요약
| 구분 | 스트립 | 셀 | 완전 일치 셀 | 평균 픽셀 일치 |
|---|---:|---:|---:|---:|
| 전체 | 29 | 678 | 322 (47.5%) | **95.47%** |
| BALD/베이스 바디 셀(혼합 스트립의 bald 행 포함) | - | 244 | 244 | **100.00%** |
| 장비 착용 knight(6 스트립, 근사 의상 포함) | 6 | 164 | 0 | 90.50% |
| NPC(4 스트립, 근사 의상 포함) | 4 | 40 | 0 | 88.95% |
| 문 12프레임(3 스타일) | 3 | 36 | 36 | **100.00%** |
| 몬스터(종족 시트 + slime/wolf 타이밍) | 2 | 42 | 42 | **100.00%** |

- **100% 픽셀 일치 스트립 10개**: `walk_bald_4dir_{240,72}`, `run_bald_4dir_{240,72}`, `attack_bald_4dir_4key_240`, `door_{tavern,chapel,arch}_12f`, `monster_species_idle_move_112`, `monster_slime_wolf_timing_54`.
- **혼합 스트립의 bald/베이스 행도 전부 100%**: `idle_knight_bald_{240,72}`의 BALD 행, `attack_knight_bald_4dir_4key_72`의 B 행, `sit_*`의 BALD 행, `attack_classes_{east,south}`의 BASE BALD 행.
- **자체 오라클 해시 검증**: `parity_selfcheck passed=222 failed=0` — 베이스 바디 169개(전 방향/체형/walk/run/attack/sit/talk/hurt/blink), 합성 53개(헤어 7+별칭·컬러, 수염 6, 표정/안경 4, 모자 7 + run 앵커 6, 스킨 틴트 3, 무기 5 + 공격 스윙 5, 좌우 미러) 모두 Go `RenderAvatarCPU` 출력과 **바이트 단위 해시 일치**.
- 액션별 평균: idle 94.00%, walk 95.12%, run 95.17%, attack 93.62%, sit_stand 97.44%, door 100%, monster 100%, npc_idle_talk 84.32%, npc_patrol 93.58%.
- 스트립 PNG 외형 치수는 29/29 레퍼런스와 동일하다.

### 2.2 성능 (release, 이 머신)
- 전체 29 스트립 + 222 해시 검증: **3.3~3.6 s** (`total_ms=3319`).
- 128×160 → 240px(192×240) 렌더+스케일 프레임 비용: **~2.57 ms(BALD idle) / ~3.62 ms(KNIGHT attack)**.
- 개발(비최적화) 빌드에서는 ~15–24 ms/프레임이었고, 1:1 레이어 블릿 고속 경로·바운딩 박스 루프·`set_logical` 고속 경로 최적화로 약 6–7배 개선됐다.

## 3. 알려진 격차 / 남은 작업
1. **전체 gear recipe 파이프라인 미포팅** (가장 큰 격차): Go의 YAML recipe 기반 layer 합성(`gear_pipeline.go`, `gear_*.go` — mask/trim/shading/material/실루엣)은 포팅하지 않았다. 현재 knight/merchant/archer/mage 및 NPC 의상은 `render_char.outfit_look`의 팔레트 레이어 근사다. 결과적으로 장비 착용 knight 스트립은 평균 90.5%, NPC keeper 84.3%, guard 93.6~93.7% 일치하며, 셀 단위 완전 일치는 0이다. Bald/무장비 합성과 헤드기어·무기·헤어·수염은 100% 일치한다. 다음 웨이브에서 `equipment_recipes.yaml`/`equipment_bindings.yaml` 로더와 gear 캔버스 레이어를 포팅하면 장비 픽셀 패리티를 100%로 올릴 수 있다.
2. **헤어/수염 아트 생성 로직**: Go의 `buildHair*`/`buildBeard*` 절차적 생성 함수를 직접 포팅하지 않고, 임시 Go 오라클로 추출한 논리 셀 테이블(`hair_art_data.blood`, 42개 헤어 + 12개 수염, 5 base64 문자/셀)을 Blood가 램프·아웃라인·모자 클립과 함께 렌더한다. 결과 픽셀은 현 Go 레퍼런스와 100% 일치하지만, 향후 Go 아트 알고리즘이 바뀌면 테이블 재추출이 필요하다(최종 Blood 저장소는 자체 완결).
3. **NPC 외형 해석**: `ResolveNpcSpec` 전체 알고리즘(시드 기반 vary 필드 스트림)을 포팅하지 않고 12개 로스터/12개 프리셋/4개 레거시 결과를 데이터 테이블로 커밋했다. 로스터 외 임의 시드 NPC는 프리셋 기본값 또는 bald로 폴백한다.
4. **초상화**: NPC 초상 10종은 실제 PNG 에셋 매핑만 제공하며, Go처럼 아바타에서 320×400 렌더 초상을 생성하는 경로는 없다.
5. **문/몬스터**: 12프레임/9종 PNG는 100% 일치하나, 야간 틴트·그림자·문 페이드 오버레이의 씬 합성은 통합 워커/기존 render_scene 몫이다(`DoorTransition.fade_alpha` API 제공).
6. **Hurt/Bow/Pull/Supine** 클립과 포즈는 상태 머신에 포함했지만 레퍼런스 스트립이 없어 스트립 비교 대상에서 제외(해시 테스트로만 커버).
7. `draw_character`는 호출 시마다 렌더한다(캐시 없음). 씬 통합 시 동일 `(spec, pose)` 프레임 캐싱 권장(향후 캐시 레이어 추가 가능).

## 4. 검증 명령 및 결과
```sh
# Blood 자체 (blood/ 디렉터리에서)
blood check
blood test --engine vm
blood test --engine native
blood build -o consolord-blood.exe
blood run --release -- --proof-sprites ../proof/blood-sprites
```
- `blood check`: ok
- `blood test --engine vm`: **56/56 통과** (머지된 main 통합 테스트 + 신규 sprite 6 포함)
- `blood test --engine native`: **56/56 통과**
- `blood build -o <out>`: ok (native 바이너리 생성 확인)
- `blood run --release -- --proof-sprites ../proof/blood-sprites`: 29 PNG + `parity_selfcheck passed=222 failed=0`, `total_ms=3533`, 240px 프레임 ~2.66ms(BALD)/3.51ms(KNIGHT)
- Go `go test ./...`: 전체 통과 (Go 코드/테스트는 수정하지 않음; 임시 오라클 파일은 모두 제거 후 커밋)
- 머지 후 최종 검증도 위와 동일하게 재실행해 통과했다.

## 5. 머지 노트 (`main 9746bae` 머지)
- `main 9746bae`(wave2 통합: UiState/Engine, HD 씬, WASM, parity 111/111)를 `cfe60fa`로 머지했다. **충돌 없이 자동 머지**됐고(`git merge main --no-edit`, ort 전략), 공유 파일은 `blood/main.blood` 한 곳만 자동 병합됐다.
- 공유 파일 처리:
  - `blood/main.blood`: main의 통합 변경을 보존하고 `--proof-sprites <dir>` 분기만 추가된 상태로 병합됐다(디버그용 `--raw-dump`는 커밋 전 제거).
  - `blood/assets_gen.blood` / `blood/assets/manifest.json`: main은 142개 에셋 그대로였고 본 브랜치의 210개(기존 142 + 신규 68) 매니페스트가 유지됐다.
  - `blood/render_tests.blood`: 에셋 수 기대값만 142→210으로 갱신(다른 테스트는 유지).
  - `blood/render_scene.blood` / `ui_screens.blood` / `embedded.blood`: 본 브랜치에서 수정하지 않아 main 변경이 그대로 반영됐다.
- 새 모듈은 독립 파일(`char_core`, `body_pose`, `motion`, `render_char`, `sprite_entities`, `sprite_proof`, `sprite_parity*`, `sprite_tests`, `hair_art_data`, `npc_avatars_data`, `proof_font`)로 추가되어 다른 워커의 렌더러/UI 변경과 독립적이다. `render_scene` 통합 워커는 `sprite_entities.*` / `render_char.draw_character` API를 바로 호출할 수 있다.

## 6. 주요 파일
- `blood/char_core.blood`, `blood/body_pose.blood`, `blood/motion.blood`, `blood/render_char.blood`
- `blood/sprite_entities.blood`, `blood/sprite_proof.blood`, `blood/sprite_parity.blood`, `blood/sprite_parity_data.blood`
- `blood/hair_art_data.blood`, `blood/npc_avatars_data.blood`, `blood/proof_font.blood`, `blood/sprite_tests.blood`
- `blood/assets/{monsters,doors,portraits,characters}/**`, `blood/assets/manifest.json`, `blood/assets_gen.blood`
- `proof/blood-sprites/**` (29 스트립, `compare/` side-by-side, `parity_vs_go_refs.json`, `parity_selfcheck.txt`, `blood_sprites_metrics.txt`)
