package codexrepo

import (
    "os"
    "path/filepath"
    "strings"
)

const (
    CodeMissingRootAGENTS      = "missing_root_agents"
    CodeMissingSetup           = "missing_codex_setup"
    CodeMissingCodexConfig     = "missing_codex_config"
    CodeMissingCustomAgent     = "missing_custom_agent"
    CodeMalformedCustomAgent   = "malformed_custom_agent"
    CodeMissingSkill           = "missing_skill"
    CodeMissingPackageAGENTS   = "missing_package_agents"
    CodeMalformedPackageAGENTS = "malformed_package_agents"
)

type Issue struct {
    Code    string
    Path    string
    Message string
}

var requiredAgentFiles = []string{
    ".codex/agents/proposer.toml",
    ".codex/agents/critic.toml",
    ".codex/agents/governance.toml",
}
var requiredSkillFiles = []string{
    ".agents/skills/critic-review/SKILL.md",
    ".agents/skills/conflict-mapper/SKILL.md",
    ".agents/skills/governance-review/SKILL.md",
}
var requiredPackageAgentFiles = []string{
    "adapter/AGENTS.md",
    "agent/AGENTS.md",
    "governance/AGENTS.md",
    "conflict/AGENTS.md",
    "prompt/AGENTS.md",
    "workflow/AGENTS.md",
}
var requiredPackageHeadings = []string{
    "## Boundaries",
    "## Testing",
    "## Review focus",
}

func Validate(root string) []Issue {
    issues := []Issue{}
    if missing(filepath.Join(root, "AGENTS.md")) {
        issues = append(issues, Issue{Code: CodeMissingRootAGENTS, Path: "AGENTS.md", Message: "root AGENTS.md is required"})
    }
    if missing(filepath.Join(root, "CODEX_SETUP.md")) {
        issues = append(issues, Issue{Code: CodeMissingSetup, Path: "CODEX_SETUP.md", Message: "root CODEX_SETUP.md is required"})
    }
    if missing(filepath.Join(root, ".codex/config.toml")) {
        issues = append(issues, Issue{Code: CodeMissingCodexConfig, Path: ".codex/config.toml", Message: "Codex config is required"})
    }
    for _, rel := range requiredAgentFiles {
        path := filepath.Join(root, rel)
        if missing(path) {
            issues = append(issues, Issue{Code: CodeMissingCustomAgent, Path: rel, Message: "custom agent definition is required"})
            continue
        }
        body, _ := os.ReadFile(path)
        if !containsAll(string(body), []string{"name", "description", "developer_instructions"}) {
            issues = append(issues, Issue{Code: CodeMalformedCustomAgent, Path: rel, Message: "custom agent definition is missing required keys"})
        }
    }
    for _, rel := range requiredSkillFiles {
        if missing(filepath.Join(root, rel)) {
            issues = append(issues, Issue{Code: CodeMissingSkill, Path: rel, Message: "skill definition is required"})
        }
    }
    for _, rel := range requiredPackageAgentFiles {
        path := filepath.Join(root, rel)
        if missing(path) {
            issues = append(issues, Issue{Code: CodeMissingPackageAGENTS, Path: rel, Message: "package AGENTS.md is required"})
            continue
        }
        body, _ := os.ReadFile(path)
        if !containsAll(string(body), requiredPackageHeadings) {
            issues = append(issues, Issue{Code: CodeMalformedPackageAGENTS, Path: rel, Message: "package AGENTS.md is missing required headings"})
        }
    }
    return issues
}

func missing(path string) bool {
    _, err := os.Stat(path)
    return err != nil
}

func containsAll(body string, needles []string) bool {
    for _, needle := range needles {
        if !strings.Contains(body, needle) {
            return false
        }
    }
    return true
}
