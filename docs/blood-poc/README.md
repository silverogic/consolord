# Blood 수직 슬라이스 PoC (`blood/`)

Consolord의 핵심 데이터·게임 규칙·i18n·CPU 렌더러·PNG 출력·CLI를 Blood 0.0.30으로 옮긴 최소 검증 패키지다. 기존 Go 코드/빌드는 수정하지 않았으며, 이 디렉터리는 산출물 증거만 담는다.

## 패키지 구성 (`blood/`)

| 파일 | 역할 |
|---|---|
| `blood/package.blood`, `package.lock` | 패키지 정의, `yaml`/`image` 의존성 고정(v0.0.30, commit `c28f0905…`) |
| `blood/embedded.blood` | `gen_embed.mjs`가 `internal/data` 5개 YAML + 로케일 2개를 생성한 문자열 상수 (`go:embed` 대체) |
| `blood/data.blood` | YAML DOM 파싱 → 클래스 5·아이템 43·도시 4(맵 포함)·몬스터 9·퀘스트 8 카탈로그 및 fit 규칙 |
| `blood/game.blood` | RNG, 플레이어/인벤토리, 장비, 무기·방어구 fit, 상점가/판매가/시장 태그, 전투, 레벨업, 엔진 초기화 |
| `blood/i18n.blood` | ko/en 로케일 로드, `%s/%d/%%` 포맷터, 언어 정규화·파싱 |
| `blood/render.blood` | RGBA `Frame`(straight-alpha 블렌딩, 도형, nearest 확대), 팔레트, ASCII 맵 타일 렌더, PNG 인코드 |
| `blood/main.blood` | CLI: `--lang --class --name --seed --out` |
| `blood/port_tests.blood` | 12개 테스트 (카탈로그, i18n, 스탯/장비, 시세, 무게, 전투, 결정성, 매직 게이트, 레벨업, 프레임버퍼/PNG, 맵 렌더) |

## 검증 결과 (2027-01-02, Windows 10.0.26300 x64)

툴체인은 저장소/시스템 PATH를 변경하지 않고 임시 폴더에서 실행했다.

- Blood `0.0.30 (#29ac5249)` + LLVM `23.1.7` (`BLOOD_CC=clang.exe`)
- `blood check` → `ok: check`
- `blood test --engine vm` → `ok listed=0 picked=12 executed=12 passed=12 failed=0 skipped=0 refused=0`
- `blood build -o consolord.exe` → 성공, `consolord.exe` 787,456 B
- `blood test --engine native` → 12/12 통과
- `consolord.exe --out ../docs/blood-poc/town.png` → 864×448 PNG 4,028 B 생성
- `consolord.exe --lang ko --class merchant --name 볼트 --seed 7 --out ../docs/blood-poc/town-ko.png` → 한글 로그·PNG 생성

실행 로그(영문):

```text
== Consolord (Blood port) ==
player: Aldric | class=knight | lv=1 | hp=119/120 | gold=68
atk=15 def=15 carry=6/12 stamina=72
screen=explore day=1 clock=9:15
-- combat log --
  Aldric the Knight begins their journey in Alderbury!
  Encountered Meadow Slime (Lv.1)!
  [Shield Bash] Dealt Meadow Slime damage to 25! (DEF UP)
  Meadow Slime strikes for 1 damage!
  Hit Meadow Slime for 13 damage!
  Defeated Meadow Slime! (+18 EXP, +8G)
  Looted: Wild Herb
wrote ../docs/blood-poc/town.png (864x448, 4028 bytes)
```

한글 실행 로그(일부):

```text
player: 볼트 | class=merchant | lv=1 | hp=93/95 | gold=117
  볼트(상인)의 모험이 알더베리에서 시작되었습니다!
  초원 슬라임(Lv.1)와(과) 마주쳤습니다!
  [금화 투척] 초원 슬라임에게 15의 피해!
```

## 재현 방법

Blood와 LLVM(Clang 16+ / `lld-link`)이 PATH 또는 `BLOOD_CC`에 준비된 환경에서:

```powershell
cd blood
node gen_embed.mjs                 # embedded.blood 재생성 (선택)
blood check
blood test --engine vm
blood build -o consolord.exe
.\consolord.exe --out ..\docs\blood-poc\town.png
.\consolord.exe --lang ko --class merchant --name 볼트 --seed 7 --out ..\docs\blood-poc\town-ko.png
blood test --engine native         # LLVM 필요
```

## 범위 한계

이 PoC는 전면 포팅이 아니라 **가능성 검증용 수직 슬라이스**다. NPC/스케줄/대화, 장비 레시피·바인딩, 지도 로딩/충돌/NPC 시야, 퀘스트 흐름, 저장/로드, `internal/gfx`의 32k LOC 렌더러, Ebiten UI/입력/텍스트, 오디오, 도구 18개, Go 테스트 318개는 포함하지 않았다. 전체 판단은 [`docs/BLOOD_PORT_FEASIBILITY.md`](../BLOOD_PORT_FEASIBILITY.md) 참고.
