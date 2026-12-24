@AGENTS.md

## OpenSpec routing

Pick the skill from the user's plain-language request; do not wait for a slash command.

- Think through an idea: `openspec-explore` (delegate searches to the `explore` agent).
- Describe a change to plan: `openspec-propose`.
- Implement a change: `spec-apply`, never `openspec-apply-change` directly.
- Close or judge a change: `spec-archive`; always ask for the user's verdict.

Do not start implementing until the user asks for it.

Before each skill or subagent, print one line: `Routing: <phase> -> <skill> | <agent or main window> | <model>, <effort> | why: <reason>`. After it, print the result and any escalation. Say "unknown" rather than guess a model or effort.