package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kyungw00k/upbit/docs"
)

// mcpInstructionsMaxRunes 설계 7절 2항: 네 조각을 합친 instructions 의 상한.
const mcpInstructionsMaxRunes = 2000

// 조각별로 구분되는 문구. 문안을 고칠 때 함께 갱신한다.
const (
	mcpBaseSnippet   = "Reply in the user's language"
	mcpAuthSnippet   = "Buying power and minimum order"
	mcpNoauthSnippet = "No API key is set"
	mcpWriteSnippet  = "Tokens last 5 min, single use"
)

func TestMCPSkillFragmentsComplete(t *testing.T) {
	// 4조각이 모두 있고 비어 있지 않으며 합계가 상한 안에 드는지 (docs/mcp-design.md 7절 4항).
	sum := 0
	for _, name := range mcpFragmentNames {
		frag, err := mcpFragment(docs.Skill, name)
		if err != nil {
			t.Fatalf("fragment %q: %v", name, err)
		}
		if frag == "" {
			t.Fatalf("fragment %q is empty", name)
		}
		if strings.Contains(frag, "<!-- mcp:") {
			t.Errorf("fragment %q must not contain another marker", name)
		}
		sum += utf8.RuneCountInString(frag)
	}
	if sum > mcpInstructionsMaxRunes {
		t.Errorf("instructions fragments sum to %d runes, want at most %d", sum, mcpInstructionsMaxRunes)
	}
	t.Logf("instructions fragments: %d runes", sum)
}

func TestMCPFragmentExtraction(t *testing.T) {
	doc := "<!-- mcp:base -->\nline1\nline2\n\n<!-- mcp:auth -->\nauth body\n<!-- mcp:write -->\nwrite body\n"
	cases := []struct {
		name string
		want string
	}{
		{"base", "line1\nline2"}, // 다음 표시 줄 앞까지. 끝 여백은 버린다
		{"auth", "auth body"},
		{"write", "write body"}, // 마지막 조각은 문서 끝까지
	}
	for _, tc := range cases {
		got, err := mcpFragment(doc, tc.name)
		if err != nil {
			t.Fatalf("fragment %q: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("fragment %q = %q, want %q", tc.name, got, tc.want)
		}
	}
	if _, err := mcpFragment(doc, "noauth"); err == nil || !strings.Contains(err.Error(), "noauth") {
		t.Errorf("missing fragment error = %v, want it to name %q", err, "noauth")
	}

	empty := "<!-- mcp:base -->\n\n<!-- mcp:auth -->\nauth body\n"
	if _, err := mcpFragment(empty, "base"); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Errorf("empty fragment error = %v, want it to say empty", err)
	}

	// 표시는 줄 전체가 일치해야 한다: 본문 안에 등장하는 주석은 조각 시작이 아니다
	inline := "see <!-- mcp:base --> inside a line\n<!-- mcp:auth -->\nauth body\n"
	if _, err := mcpFragment(inline, "base"); err == nil {
		t.Error("inline marker mention must not start a fragment")
	}
}

func TestMCPInstructionsCombinations(t *testing.T) {
	cases := []struct {
		name        string
		opts        mcpOptions
		wantInclude []string
		wantExclude []string
	}{
		{
			name:        "no key",
			opts:        mcpOptions{exec: (&fakeExec{}).run},
			wantInclude: []string{mcpBaseSnippet, mcpNoauthSnippet},
			wantExclude: []string{mcpAuthSnippet, mcpWriteSnippet},
		},
		{
			// 키 없이 --allow-write 를 주면 키 없음과 같다 (설계 5절 1항)
			name:        "no key with allow-write",
			opts:        mcpOptions{writeGroups: []string{"order", "lending"}, exec: (&fakeExec{}).run},
			wantInclude: []string{mcpBaseSnippet, mcpNoauthSnippet},
			wantExclude: []string{mcpAuthSnippet, mcpWriteSnippet},
		},
		{
			name:        "key read only",
			opts:        mcpOptions{hasAuth: true, exec: (&fakeExec{}).run},
			wantInclude: []string{mcpBaseSnippet, mcpAuthSnippet},
			wantExclude: []string{mcpNoauthSnippet, mcpWriteSnippet},
		},
		{
			name:        "key order group",
			opts:        mcpOptions{hasAuth: true, writeGroups: []string{"order"}, exec: (&fakeExec{}).run},
			wantInclude: []string{mcpBaseSnippet, mcpAuthSnippet, mcpWriteSnippet},
			wantExclude: []string{mcpNoauthSnippet},
		},
		{
			// lending 등 order 밖의 그룹만 켜도 write 조각은 붙는다 (쓰기 그룹이 하나 이상이면)
			name:        "key lending only",
			opts:        mcpOptions{hasAuth: true, writeGroups: []string{"lending"}, exec: (&fakeExec{}).run},
			wantInclude: []string{mcpBaseSnippet, mcpAuthSnippet, mcpWriteSnippet},
			wantExclude: []string{mcpNoauthSnippet},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cs := connectMCP(t, tc.opts)
			init := cs.InitializeResult()
			if init == nil {
				t.Fatal("no initialize result")
			}
			instr := init.Instructions
			if instr == "" {
				t.Fatal("instructions are empty")
			}
			for _, want := range tc.wantInclude {
				if !strings.Contains(instr, want) {
					t.Errorf("instructions missing %q:\n%s", want, instr)
				}
			}
			for _, banned := range tc.wantExclude {
				if strings.Contains(instr, banned) {
					t.Errorf("instructions must not contain %q:\n%s", banned, instr)
				}
			}
			if strings.Contains(instr, "<!-- mcp:") {
				t.Errorf("instructions must not carry fragment markers:\n%s", instr)
			}
			if n := utf8.RuneCountInString(instr); n > mcpInstructionsMaxRunes {
				t.Errorf("instructions are %d runes, want at most %d", n, mcpInstructionsMaxRunes)
			}
		})
	}
}

// TestSkillFilesIdentical docs/skill.md 와 .agents/skills/upbit/SKILL.md 가 바이트 단위로 같은지
// 검사한다 (docs/mcp-design.md 9절 Q9). 스킬 사용자가 낡은 규칙을 보지 않게 하려는 검사다.
func TestSkillFilesIdentical(t *testing.T) {
	skill, err := os.ReadFile(filepath.Join("..", "..", "docs", "skill.md"))
	if err != nil {
		t.Fatalf("read docs/skill.md: %v", err)
	}
	copyPath := filepath.Join("..", "..", ".agents", "skills", "upbit", "SKILL.md")
	skillCopy, err := os.ReadFile(copyPath)
	if err != nil {
		t.Fatalf("read .agents/skills/upbit/SKILL.md: %v", err)
	}
	if string(skill) != string(skillCopy) {
		t.Error("docs/skill.md and .agents/skills/upbit/SKILL.md differ; copy the updated file")
	}
}

// TestMCPBinaryInitializeInstructions 실제 바이너리가 initialize 응답에 조합된 instructions 를
// 싣는지 확인한다: go:embed 된 skill.md → mcpInstructions → ServerOptions 전달 경로 전체.
func TestMCPBinaryInitializeInstructions(t *testing.T) {
	req := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}` + "\n"
	cmd := exec.Command(buildUpbitBinary(t), "mcp", "--allow-write=order")
	// 기존 이진 계층 테스트와 같은 가짜 키 관례. 실제 키를 값으로 쓰지 않는다.
	cmd.Env = testEnv([]string{
		localeEN,
		"UPBIT_ACCESS_KEY=test-access",
		"UPBIT_SECRET_KEY=test-secret",
	})
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()

	// 서버는 stdin EOF 에서 처리 중인 요청을 버리므로(binaryToolsList 참고) 응답을 먼저 읽는다.
	if _, err := io.WriteString(stdin, req); err != nil {
		t.Fatalf("write initialize: %v (stderr: %s)", err, errOut.String())
	}
	lines := bufio.NewScanner(stdoutPipe)
	if !lines.Scan() {
		t.Fatalf("no initialize response (stderr: %s)", errOut.String())
	}
	line := lines.Text()
	stdin.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatalf("upbit mcp: %v (stderr: %s)", err, errOut.String())
	}

	var msg struct {
		Result struct {
			Instructions string `json:"instructions"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		t.Fatalf("stdout must carry the initialize JSON-RPC response, got %q: %v", line, err)
	}
	instr := msg.Result.Instructions
	for _, want := range []string{mcpBaseSnippet, mcpAuthSnippet, mcpWriteSnippet} {
		if !strings.Contains(instr, want) {
			t.Errorf("initialize instructions missing %q:\n%s", want, instr)
		}
	}
	if strings.Contains(instr, mcpNoauthSnippet) || strings.Contains(instr, "<!-- mcp:") {
		t.Errorf("key+order instructions must not carry the noauth fragment or markers:\n%s", instr)
	}
}

// ── mcp_test.go 의 자리 표시자 검사(t-003 골격)를 t-005 계약으로 바꾼다 ──

// TestMCPInitializeInstructionsAndPrompts initialize 결과가 조합별 instructions 를 내리고
// prompts capability 를 켠다. prompts/list 내용은 mcp_prompts_test.go 가 검사한다.
func TestMCPInitializeInstructionsAndPrompts(t *testing.T) {
	for _, opts := range []mcpOptions{
		{exec: (&fakeExec{}).run},
		{hasAuth: true, exec: (&fakeExec{}).run},
		{hasAuth: true, writeGroups: []string{"order", "lending"}, exec: (&fakeExec{}).run},
	} {
		cs := connectMCP(t, opts)
		init := cs.InitializeResult()
		if init == nil {
			t.Fatalf("opts %+v: no initialize result", opts)
		}
		if init.Instructions == "" {
			t.Errorf("opts %+v: instructions are empty", opts)
		}
		if init.Capabilities == nil || init.Capabilities.Tools == nil {
			t.Errorf("opts %+v: tools capability missing", opts)
		}
		if init.Capabilities == nil || init.Capabilities.Prompts == nil {
			t.Errorf("opts %+v: prompts capability missing", opts)
		}
	}
}
