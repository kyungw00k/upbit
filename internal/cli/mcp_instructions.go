package cli

import (
	"fmt"
	"strings"

	"github.com/kyungw00k/upbit/docs"
)

// mcpFragmentNames skill.md 의 Agent rules 절을 나누는 조각 표시 이름 (docs/mcp-design.md 7절 2항).
// 순서는 항상 base → auth/noauth → write.
var mcpFragmentNames = []string{"base", "auth", "noauth", "write"}

// mcpFragmentMarker 조각을 여는 표시 줄. HTML 주석이라 렌더링에 보이지 않는다 (9절 Q8).
func mcpFragmentMarker(name string) string { return "<!-- mcp:" + name + " -->" }

// mcpFragment doc 에서 <!-- mcp:name --> 줄 다음부터 다음 표시 줄(마지막 조각이면 문서 끝)까지를
// 잘라 양쪽 끝 여백을 버리고 돌려준다. 조각이 없거나 비면 오류다: 문안은 빌드에 포함된
// docs/skill.md 가 유일한 정본이므로 조각이 비는 것은 문서 훼손이고 조용히 넘기면 안 된다.
func mcpFragment(doc, name string) (string, error) {
	marker := mcpFragmentMarker(name)
	lines := strings.Split(doc, "\n")
	start := -1
	for i, ln := range lines {
		if strings.TrimSpace(ln) == marker {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return "", fmt.Errorf("mcp: instructions fragment %q is missing from docs/skill.md", name)
	}
	var body []string
	for _, ln := range lines[start:] {
		if strings.HasPrefix(strings.TrimSpace(ln), "<!-- mcp:") {
			break
		}
		body = append(body, ln)
	}
	frag := strings.TrimSpace(strings.Join(body, "\n"))
	if frag == "" {
		return "", fmt.Errorf("mcp: instructions fragment %q is empty in docs/skill.md", name)
	}
	return frag, nil
}

// mcpInstructions 키 유무와 쓰기 그룹으로 조각을 골라 이어 붙인다. 세 가지 조합이 나온다:
// 키 없음(base+noauth), 키 있음 읽기(base+auth), 키 있음 쓰기(base+auth+write).
// 키 없이 --allow-write 를 주면 쓰기 도구가 등록되지 않으므로 키 없음과 같다 (설계 5절 1항).
func mcpInstructions(opts mcpOptions) (string, error) {
	names := []string{mcpFragmentNames[0]}
	if opts.hasAuth {
		names = append(names, "auth")
	} else {
		names = append(names, "noauth")
	}
	if opts.hasAuth && len(opts.writeGroups) > 0 {
		names = append(names, "write")
	}
	frags := make([]string, 0, len(names))
	for _, n := range names {
		frag, err := mcpFragment(docs.Skill, n)
		if err != nil {
			return "", err
		}
		frags = append(frags, frag)
	}
	// 조각을 단일 개행으로 잇는다: 총 상한 2,000자(테스트가 검사) 안에서 규칙을 한 덩어리로.
	return strings.Join(frags, "\n"), nil
}
