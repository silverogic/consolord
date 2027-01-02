# WP-3 · 03 캐릭터 색상 기준

공용 캐릭터 잉크는 ui.OutlineCharacter(#311F27)로 유지한다. 03 바디의 외곽선은 불투명 검정(#000000)이며 피부의 그림자·중간색·밝은색은 각각 #B45D3A, #F19B62, #FFBE86이다. 초상화용 SkinToneRamp와 바디 원색은 용도가 다르다. 피부·머리 레이어의 곱셈 보정색은 ui.SkinColorScale과 ui.HairColorScale에서 관리한다.

go test ./internal/ui ./internal/gfx -run 'Palette|Outline|ColorScale' 명령으로 검사한다. TestBaseCharacterPalette03은 네 체형의 정면 대기 프레임에서 128×160 크기와 불투명 색상 존재 여부를 확인한다. 포즈별 픽셀 위치와 면적은 고정하지 않는다.
