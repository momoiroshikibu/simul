# Codex setup for simul

This repository includes Codex-oriented artifacts:

- `AGENTS.md` for project-level instructions
- `.codex/config.toml` for subagent limits
- `.codex/agents/*.toml` for project-scoped custom agents
- `.agents/skills/*/SKILL.md` for reusable skills

## Suggested workflow

1. Start Codex at the repository root.
2. Let Codex load `AGENTS.md`.
3. For broad tasks, ask Codex to spawn:
   - `critic` for adversarial review
   - `governance` when public API, architecture rules, or escalation semantics change
4. Use the skills explicitly if needed:
   - `$critic-review`
   - `$conflict-mapper`
   - `$governance-review`

## Example prompts

- "Use $critic-review on this branch versus main and summarize blocking findings."
- "Spawn a proposer and a critic, have them disagree productively, and then map the conflicts."
- "Use $governance-review to decide whether this change requires human approval."

## Notes

The custom agents use different model profiles on purpose:
- `proposer`: faster implementation bias
- `critic`: higher-reasoning review bias
- `governance`: lighter but policy-focused review bias
