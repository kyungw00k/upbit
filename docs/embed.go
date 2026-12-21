// Package docs 문서 파일을 빌드 결과에 포함한다.
//
// go:embed 패턴에 .. 를 쓸 수 없어(internal/cli 에서 ../../docs/skill.md 불가)
// 파일이 있는 이 디렉터리에 Go 파일을 둔다 (docs/mcp-design.md 7절 4항 A).
package docs

import _ "embed"

// Skill docs/skill.md 본문. internal/cli 가 <!-- mcp:이름 --> 표시 구간을 잘라
// instructions 로 조합한다. 빌드 시점에 고정되므로 바이너리는 항상 최신 문안을 담는다.
//
//go:embed skill.md
var Skill string
