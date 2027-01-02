# Blood 전체연결 빌드 의존성 보고서 (Wave 4 최종)

- 작성: 2027-01-03 (KST) · 최종 통합 웨이브 기준
- 대상: `blood/package.blood`, `blood/*.blood`, `blood/web/**`, `blood/data_source/**`, `blood/assets/**`, `blood/testdata/**`

## 결론

**Blood 빌드·테스트·런타임에 Go(`internal/`, `docs/BLOOD_PORT_SPECS/`, `go` 명령) 의존이 없습니다.**
`blood/` 디렉터리만 별도 복사한 환경(Go 코드/`go.mod` 없음)에서 `blood check`,
`blood test --engine vm|native`, 네이티브/WASM 빌드가 모두 동작합니다.

| 데이터/산출물 | 커밋된 자체완결 위치 (`blood/` 내부) |
|---|---|
| 카탈로그 YAML (classes/items/monsters/world/quests/npcs/roster/equipment_*) | `blood/data_source/data/*.yaml` |
| 로케일 (`ko`, `en`) | `blood/data_source/locales/{ko,en}.yaml` |
| KS X 1001 한글 목록 / 폰트 | `blood/data_source/hangul_ksx1001.txt`, `font.otf` |
| 골든 픽스처(정적 테스트 데이터) | `blood/testdata/golden/*.json` |
| 임베드 결과 | `blood/embedded.blood`, `blood/i18n_catalog.blood` |
| 아틀라스 PNG + 메트릭 | `blood/web/ui/atlas_{16,22,30}.png`, `atlas_manifest.json`, `blood/ui_atlas.blood` |
| 오디오 WAV + 매니페스트 | `blood/web/audio/*.wav`, `audio_manifest.json` |
| 그래픽 PNG 266개 (건물 56·프롭·타일·스케너리·몬스터·페이퍼돌·초상·문·캐릭터) | `blood/assets/**` + `blood/assets_gen.blood` |
| 맵/건물 메타 | `blood/assets/maps/world.yaml`, `building_meta.json`, `blood/maps_gen.blood` |

재생성 스크립트(모두 Node, `blood/` 내부만 읽음):

- `node blood/gen_embed.mjs` → `embedded.blood`
- `node blood/web/tools/gen_i18n_embed.mjs` → `i18n_catalog.blood`
- `node blood/gen_embed_assets.mjs` → `assets_gen.blood`, `maps_gen.blood`, `manifest.json`
- `node blood/web/tools/gen_audio.mjs` → `web/audio/*.wav`, `audio_manifest.json`
- `blood/web/tools/gen_atlas.go.txt`는 오프라인 오라클(Go)이며 **빌드/테스트/런타임에서 컴파일되지 않음**.
  출력물은 커밋되어 있고 입력은 `blood/data_source/**` + `blood/testdata/golden/catalog_export.json`뿐입니다.
- `blood/sprite_proof.blood`, `sprite_proof2.blood` 및 `sprite_parity*_data.blood`의 증명 해시/오라클 데이터도
  모두 Blood 소스로 커밋되어 Go 없이 실행됩니다.

## 검증 방법 (참조 경로 검사)

```powershell
# 스크립트/런타임/테스트에서 실제 파일 읽기 또는 Go 명령 호출이 없는지 확인
rg -n "internal/|BLOOD_PORT_SPECS|go (run|test|build|generate|install|mod|vet|fmt)" blood `
  --glob "*.mjs" --glob "*.js" --glob "*.html" --glob "*.json" --glob "*.txt" --glob "*.blood"

# 결과 분류:
# 1) 런타임/스크립트 경로 참조: 0건
# 2) 남는 매치는 (a) Blood 주석의 포팅 출처 설명, (b) testdata/golden/*.json 및
#    assets/*.json의 provenance 메타데이터 문자열, (c) gen_atlas.go.txt의 오프라인 오라클 안내 주석뿐.
```

- `blood/testdata/golden/*.json`은 Go 오라클이 생성한 정적 기대값이지만, Blood 테스트는
  `blood/embedded.blood`에 임베드된 사본만 사용하며 원본 파일을 읽지 않습니다.
- Go verifier(`docs/BLOOD_PORT_SPECS/golden/verify`)는 최종 삭제 전 선택적 교차검증 도구이며,
  Blood 빌드/테스트/런타임 경로에 포함되지 않습니다.
- Go `go test ./...`는 마지막 확인 시점까지 변경 없이 통과했습니다(Go 파일 미수정).

## 요약

- **빌드/테스트/런타임 Go 의존: 없음.**
- **자체완결성**: `blood/` 단독 복사 환경 검증 로그 `proof/blood-final/logs/standalone.log` 참조.
- **삭제 가능(Go 최종 정리 시)**: `internal/`, `cmd/`, `testdata/`, `go.mod`, `go.sum`,
  `docs/BLOOD_PORT_SPECS/`, `blood-phase0/`, `blood-phase1/`, `Consolord-Base-04-ShadowEngine.exe~`,
  `WP-10_COMPLETION_REPORT.md`, Go CI 워크플로. `blood/`, `proof/blood-final/`, 최종 보고서/문서는 유지.
