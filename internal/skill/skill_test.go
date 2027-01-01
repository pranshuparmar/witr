package skill

import (
	"os"
	"strings"
	"testing"
)

const published = "../../plugins/witr/skills/witr/SKILL.md"

// The plugin's guide is the one people read and edit; the binary prints this
// package's copy.
func TestGuideMatchesThePlugins(t *testing.T) {
	data, err := os.ReadFile(published)
	if os.IsNotExist(err) {
		t.Skip("the plugin isn't in this source tree (packaged builds ship only the Go sources)")
	}
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != Guide {
		t.Error("internal/skill/SKILL.md differs from the plugin's; after editing that one, run:\n  cp plugins/witr/skills/witr/SKILL.md internal/skill/SKILL.md")
	}
}

// Agents read a skill file by its front matter, so the guide saved from
// `witr skill` must open with it.
func TestGuideIsASkillFile(t *testing.T) {
	head, _, ok := strings.Cut(strings.ReplaceAll(strings.TrimPrefix(Guide, "---"), "\r\n", "\n"), "\n---\n")
	if !strings.HasPrefix(Guide, "---") || !ok || !strings.Contains(head, "\nname: witr\n") || !strings.Contains(head, "\ndescription: ") {
		t.Errorf("the guide should open with a skill's name and description, got:\n%.200s", Guide)
	}
}
