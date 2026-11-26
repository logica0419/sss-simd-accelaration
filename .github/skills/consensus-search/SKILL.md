---
name: consensus-search
description: 'Search peer-reviewed papers via Consensus MCP. Use when the user asks for literature, prior work, or cited evidence. Enforces the Free-plan budget.'
argument-hint: 'Research question in one sentence'
---

# Consensus Search

Free plan: 30 MCP calls/month shared. Never call without explicit user approval for the query.

## Procedure

1. Restate the query in one sentence and state the remaining budget if known; ask for approval.
2. Call `mcp_consensus_aca_search` once with only `query` (no filters unless the user names them). Prefer `page_size` 10; use up to 100 only for a broad survey.
3. Batch at most 3 searches at a time. On rate limit, wait 30s before retry.
4. Report findings with inline citations `[1]`, `[2]` and a reference list with exact URLs from the tool result. Include any upgrade/usage message from the result verbatim at the end.
5. Log the query and call count in the current `notes/YYYY-MM-DD-slug/NOTE.md`.
