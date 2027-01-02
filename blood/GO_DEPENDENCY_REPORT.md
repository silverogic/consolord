# Blood 자체완결 데이터/빌드 의존성 보고서 (Wave 3)

작성: 2027-01-02 · 기준 브랜치 `silverogic/blood-integrate` (wave3)

## 결론

**Blood 빌드·테스트·런타임에는 Go(또는 `internal/`, `docs/BLOOD_PORT_SPECS/`) 의존성이 없다.**
Blood 패키지(`blood/package.blood` + `blood/*.blood` + `blood/web/**`)는 다음 커밋된 자체 소스만 읽는다.

| 용도 | 커밋된 소스 (모두 `blood/` 내부) |
|---|---|
| 카탈로그 YAML (`CLASSES/ITEMS/MONSTERS/WORLD/QUESTS/NPCS/NPC_ROSTER/EQUIPMENT_*`) | `blood/data_source/data/*.yaml` |
| 로케일 (`ko`, `en`) | `blood/data_source/locales/{ko,en}.yaml` |
| KS X 1001 한글 2350음절 목록 | `blood/data_source/hangul_ksx1001.txt` |
| 아틀라스 재생성용 글꼴 (GNU Unifont 15.1.01, OFL/GPL+embedding) | `blood/data_source/font.otf` |
| 골든 패리티 픽스처(정적 JSON, 테스트 전용) | `blood/testdata/golden/*.json` |
| 임베드 결과 | `blood/embedded.blood`, `blood/i18n_catalog.blood` (생성물 커밋) |
| 아틀라스 PNG/메트릭 | `blood/web/ui/atlas_{16,22,30}.png`, `blood/web/ui/atlas_manifest.json`, `blood/ui_atlas.blood` |
| 오디오 WAV/매니페스트 | `blood/web/audio/*.wav`, `audio_manifest.json` |
| 그래픽 PNG(210개, 캐릭터·몬스터·문·초상·HD 씬) | `blood/assets/**` + `blood/assets_gen.blood` |

- `blood/gen_embed.mjs` → `blood/data_source/**` + `blood/testdata/golden/**`만 읽는다.
- `blood/web/tools/gen_i18n_embed.mjs` → `blood/data_source/locales/*.yaml`만 읽는다.
- `blood/web/tools/gen_atlas.go.txt` → `blood/data_source/**` + `blood/testdata/golden/catalog_export.json`만 읽는다(아래 외부 오라클 참고).
- `blood/gen_embed_assets.mjs` → `blood/assets/**`만 읽는다.
- `blood/web/tools/gen_audio.mjs` → 외부 입력 없이 스크립트 내 레시피로 `blood/web/audio/*.wav`를 생성한다.
- `blood check`, `blood test --engine vm|native`, `blood build`, `blood run` 중 어떤 것도 `internal/`·`docs/`를 읽지 않는다.
- Go `go test ./...`는 기존 그대로 통과하며 Blood 변경은 Go 소스를 수정하지 않았다.

## 검증 방법

```powershell
# Blood 내부에서 외부 경로 참조 검색 (주석/문서 문자열 제외)
rg -n "internal/|BLOOD_PORT_SPECS|docs/" blood --glob "*.mjs" --glob "*.js" --glob "*.blood" --glob "*.json"
# -> gen_embed.mjs의 주석 문구 외에는 빌드/테스트/런타임 경로 없음
```

- `blood/testdata/golden/*.json`은 원래 Go 오라클이 생성한 정적 산출물이지만, 이제 Blood 저장소 안에 커밋된 **정적 테스트 데이터**로만 사용된다(재생성 시 Go 오라클이 필요할 수 있음). Blood 테스트는 `consolord.embedded.*`로 임베드된 사본만 읽는다.
- `go test ./...`와 `docs/BLOOD_PORT_SPECS/golden/verify` 비교는 포트 기간의 **외부 오라클 검증**으로만 남아 있으며 Blood 빌드/테스트/런타임 경로에 포함되지 않는다.

## 빌드/테스트 외부 도구 (오라클/개발 편의, 런타임 아님)

| 도구 | 위치 | 런타임/빌드 의존? | 비고 |
|---|---|---|---|
| 아틀라스 생성기 | `blood/web/tools/gen_atlas.go.txt` | **아니오** (커밋된 출력만 사용) | Go + `golang.org/x/image`로 한 번 실행해 `blood/web/ui/atlas_*.png`와 `blood/ui_atlas.blood`를 생성. 입력은 모두 `blood/data_source/**`와 `blood/testdata/golden/catalog_export.json`. |
| 스프라이트 증명 | `blood/sprite_proof.blood` | 아니오 (`blood run --release -- --proof-sprites`) | Wave2 산출물, Go 오라클 해시 데이터는 `blood/sprite_parity_data.blood`에 커밋됨 |
| 웹 증명 | `blood/web/tools/proof_play.mjs`, `proof_integrate.mjs`, `proof.mjs` | 아니오 | Node + Chrome headless만 사용, 정적 사이트와 빌드된 WASM/EXE를 구동 |
| 골든 verifier | `docs/BLOOD_PORT_SPECS/golden/verify` | 아니오 | Go 오라클 비교용 외부 도구(포트 종료 후 삭제 예정) |
| 네이티브 오디오 | `blood/audio_native.blood` (winmm `PlaySoundW`) | 선택적(네이티브 CLI `--audio-test`만) | WASM 빌드는 winmm 심볼을 참조하지 않으며, 파일/장치가 없으면 false 반환 후 상태 로그 폴백 |

## 남은 임시 Go 의존 항목

- **빌드/테스트/런타임: 없음.**
- 외부 오라클(선택): `docs/BLOOD_PORT_SPECS/golden/verify`는 Go 비교 도구로만 남아 있으며 최종 Go 삭제 시 함께 제거해도 Blood에는 영향이 없다.
- `gen_atlas.go.txt`는 Go로 작성된 오프라인 생성기이지만 입력·출력이 모두 `blood/` 내부이고, 생성 결과가 커밋되어 있어 Go 툴체인 없이도 Blood를 빌드/테스트/실행할 수 있다.
