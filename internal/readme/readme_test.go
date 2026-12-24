package readme

import (
	"os"
	"strings"
	"testing"
)

// TestSnippetsMatchREADME checks that every ```go block in README.md appears in
// snippets_test.go, so that every README snippet is code that compiles.
//
// A block is split into chunks at blank lines, and each chunk must appear in the
// snippets as consecutive lines. Lines are compared with their whitespace normalised,
// so indentation and the spaces gofmt uses to align comments do not matter. The split
// lets a block's import line sit among the file's imports while its statements sit in
// a function.
func TestSnippetsMatchREADME(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("snippets_test.go")
	if err != nil {
		t.Fatal(err)
	}
	lines := normalize(string(source))

	blocks := goBlocks(string(readme))
	if len(blocks) == 0 {
		t.Fatal("README.md has no ```go blocks; has the format changed?")
	}
	for _, b := range blocks {
		for _, chunk := range strings.Split(b.code, "\n\n") {
			want := normalize(chunk)
			if len(want) > 0 && !contains(lines, want) {
				t.Errorf("README.md line %d: this part of a ```go block is not in snippets_test.go, so it is not known to compile:\n%s",
					b.line, chunk)
			}
		}
	}
}

func TestGoBlocks(t *testing.T) {
	md := "intro\n```go\na := 1\n\nb := 2\n```\n```bash\nls\n```\n\n```go\nc()\n```\n"
	blocks := goBlocks(md)
	if len(blocks) != 2 || blocks[0].code != "a := 1\n\nb := 2" || blocks[0].line != 3 ||
		blocks[1].code != "c()" || blocks[1].line != 12 {
		t.Fatalf("goBlocks = %+v", blocks)
	}
	if !contains(normalize("x\n\tif a  {\n\t\tb()  // c\n}\n"), normalize("if a {\nb() // c")) {
		t.Error("contains does not ignore indentation and spacing")
	}
	if contains(normalize("a\nb\nc"), normalize("a\nc")) {
		t.Error("contains matched lines that are not consecutive")
	}
}

type block struct {
	line int // the line of the first line of code, counting from 1
	code string
}

// goBlocks returns the contents of the fenced ```go blocks of a Markdown document.
func goBlocks(md string) []block {
	var blocks []block
	var cur []string
	start, inGo, inOther := 0, false, false
	for i, l := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(l)
		switch {
		case inGo && trimmed == "```":
			blocks = append(blocks, block{line: start, code: strings.Join(cur, "\n")})
			inGo, cur = false, nil
		case inGo:
			cur = append(cur, l)
		case inOther && trimmed == "```":
			inOther = false
		case inOther:
		case trimmed == "```go":
			inGo, start = true, i+2
		case strings.HasPrefix(trimmed, "```"):
			inOther = true
		}
	}
	return blocks
}

// normalize returns the non-empty lines of s with runs of whitespace collapsed to a
// single space and leading and trailing whitespace removed.
func normalize(s string) []string {
	var out []string
	for l := range strings.SplitSeq(s, "\n") {
		if f := strings.Fields(l); len(f) > 0 {
			out = append(out, strings.Join(f, " "))
		}
	}
	return out
}

// contains reports whether want occurs in lines as consecutive elements.
func contains(lines, want []string) bool {
	for i := 0; i+len(want) <= len(lines); i++ {
		match := true
		for j, w := range want {
			if lines[i+j] != w {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
