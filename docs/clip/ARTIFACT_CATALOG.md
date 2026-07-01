# Context-Engineering Artifact Catalog

Grounding reference for [`RESEARCH_PLAN.md`](./RESEARCH_PLAN.md). This is the **matcher
registry as prose** — the set of on-disk conventions `clip` must discover, parse, and
normalize. Verified against official docs (Anthropic `code.claude.com`, `docs.cursor.com`,
GitHub/VS Code docs, `aider.chat`, `docs.cline.bot`, `docs.continue.dev`, Gemini CLI repo,
`openai/codex` source, `agents.md`) as of **July 2026**.

Confidence: Claude Code, Cursor, Copilot, Aider, Windsurf, Gemini CLI, Cline, Continue.dev,
and `AGENTS.md` are high-confidence. Amazon Q / Roo / Zed / Kiro are lighter-touch — re-verify
before hardcoding.

Legend — **Format**: `md` (plain markdown), `md+fm` (markdown + YAML frontmatter),
`json`/`yaml`/`toml`. **Activation**: how the tool decides to apply the artifact.

---

## 1. Claude Code (uses `CLAUDE.md`, does *not* natively read `AGENTS.md`)

### Memory — `CLAUDE.md` (`md`, no frontmatter)
| Scope | Path |
|---|---|
| Managed | macOS `/Library/Application Support/ClaudeCode/CLAUDE.md` · Linux `/etc/claude-code/CLAUDE.md` · Windows `C:\Program Files\ClaudeCode\CLAUDE.md` (or `claudeMd` key in `managed-settings.json`) |
| User | `~/.claude/CLAUDE.md` |
| Project | `./CLAUDE.md` **or** `./.claude/CLAUDE.md` |
| Local | `./CLAUDE.local.md` (gitignored) |
| Nested | `<subdir>/CLAUDE.md`, `<subdir>/CLAUDE.local.md` (loaded lazily when files in subtree are read) |

- **Load order:** walk root→cwd, all files **concatenated** (not overridden). Ancestors load
  fully at launch; subdir files load on demand.
- **Imports:** `@path/to/file` (relative/absolute/`~`), recursive ≤4 hops; ignored inside
  code blocks. HTML comments `<!-- -->` stripped before injection.
- `AGENTS.md`: not read directly — convention is `@AGENTS.md` import or symlink. `/init`
  reads existing `AGENTS.md`, `.cursorrules`, `.windsurfrules`, `.devin/rules/`.

### `.claude/rules/*.md` (`md+fm`, optional) · also `~/.claude/rules/`
- Recursive, subdirs allowed. Optional frontmatter `paths` (list of globs) → path-scoped
  load; no `paths` = always loaded.

### Subagents — `.claude/agents/*.md` (`md+fm`; body = system prompt)
Paths: `.claude/agents/` (project), `~/.claude/agents/` (user), plugin `agents/`. Subdir =
namespace. Frontmatter: `name`*, `description`*, `tools`, `disallowedTools`, `model`,
`permissionMode`, `maxTurns`, `skills`, `mcpServers`, `hooks`, `memory`, `background`,
`effort`, `isolation`, `color`, `initialPrompt`.

### Skills — `.claude/skills/<name>/SKILL.md` (`md+fm`)
Cross-tool Agent Skills standard. **Commands are now merged into skills** (`commands/deploy.md`
and `skills/deploy/SKILL.md` both create `/deploy`). Paths: project/user/plugin/nested.
Command name = **directory name**. Can bundle `reference.md`, `scripts/`, `examples/`.
Frontmatter (all optional; `description` recommended): `name`, `description`, `when_to_use`,
`argument-hint`, `arguments`, `disable-model-invocation`, `user-invocable`, `allowed-tools`,
`disallowed-tools`, `model`, `effort`, `context` (`fork`), `agent`, `hooks`, `paths`, `shell`.
Body substitutions: `$ARGUMENTS`, `$N`, `$name`, `${CLAUDE_*}`; dynamic `` !`cmd` `` / ` ```! `.

### Legacy commands — `.claude/commands/*.md` (`md+fm`, still supported)
Project + `~/.claude/commands/`; subdirs namespace. `$ARGUMENTS`/`$1`, `!` bash, `@` file refs.

### Hooks (`json` in `settings.json`; plugin `hooks/hooks.json`; skill/agent frontmatter)
`hooks.<Event>[].matcher` + `hooks[]` handlers, `type`: `command|http|mcp_tool|prompt|agent`.
**30+ events**: `SessionStart`, `Setup`, `SessionEnd`, `UserPromptSubmit`,
`UserPromptExpansion`, `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `PostToolBatch`,
`PermissionRequest`, `PermissionDenied`, `Notification`, `MessageDisplay`, `SubagentStart`,
`SubagentStop`, `TaskCreated`, `TaskCompleted`, `Stop`, `StopFailure`, `TeammateIdle`,
`InstructionsLoaded`, `ConfigChange`, `CwdChanged`, `FileChanged`, `WorktreeCreate`,
`WorktreeRemove`, `PreCompact`, `PostCompact`, `Elicitation`, `ElicitationResult`.
Placeholders: `${CLAUDE_PROJECT_DIR}`, `${CLAUDE_PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_DATA}`.
**Security-relevant: `command` hooks run shell.**

### Output styles — `.claude/output-styles/<name>.md` (`md+fm`: `name`, `description`)
### Settings (`json`) — Managed / `~/.claude/settings.json` / `.claude/settings.json` / `.claude/settings.local.json`
Schema `https://json.schemastore.org/claude-code-settings.json`. Keys: `permissions`,
`hooks`, `env`, `model`, `outputStyle`, `agent`, `statusLine`, `autoMemoryEnabled`,
`claudeMd`, `skillOverrides`, `allowedMcpServers`/`deniedMcpServers`, `effortLevel`, …
Precedence: Managed > CLI > local > project > user.

### Plugins & marketplaces (`json`)
`.claude-plugin/plugin.json` (`name`*, `description`*, `version`, `author`, `homepage`,
`repository`, `license`; component paths `skills`/`agents`/`commands`/`hooks`/`mcpServers`).
`.claude-plugin/marketplace.json` (`plugins[]`).

### MCP (`json`)
Local (default) → `~/.claude.json` (per project) · Project → `.mcp.json` at root (checked in)
· User → `~/.claude.json`. `.mcp.json`: `{ "mcpServers": { "<name>": … } }`. stdio:
`command`, `args`, `env` (`${VAR}`), `timeout`. Remote: `type` (`http`/`streamable-http`/
`sse`/`ws`), `url`, `headers`. **Security-relevant: grants external tool access.**

---

## 2. Cross-tool standard: `AGENTS.md` (`md`, no frontmatter)
- Repo root + **nested** (`packages/api/AGENTS.md`); walk from edited file up, **closest
  wins**, don't pass project root. User-level `~/.codex/AGENTS.md` / `~/.agents/AGENTS.md`.
- Codex local override: `AGENTS.override.md`. No required headings.
- Released Aug 2025 (OpenAI); stewarded by the **Agentic AI Foundation** (Linux Foundation,
  formed Dec 2025 with MCP & goose). Read by Codex, Cursor, Copilot, Gemini CLI, Aider,
  Windsurf, Zed, Jules, Factory, RooCode, goose, opencode, Warp, JetBrains Junie, Amp,
  GitLab Duo, and ~others (20k+ repos). **Claude Code imports rather than reads it.**

---

## 3. Cursor
- `.cursorrules` (root, `md`/text, **deprecated**).
- `.cursor/rules/*.mdc` (`md+fm`; **must be `.mdc`** — plain `.md` here is ignored). Nested
  `<subdir>/.cursor/rules/*.mdc` supported. Frontmatter: `description`, `globs`, `alwaysApply`.
  Four activation types from those 3 fields:
  - **Always** — `alwaysApply: true`
  - **Auto Attached** — `alwaysApply: false` + `globs` match
  - **Agent Requested** — `alwaysApply: false` + `description` (model decides)
  - **Manual** — `@rule-name` mention
- Ignore: `.cursorignore` (AI + indexing), `.cursorindexingignore` (indexing only).
- Also reads `AGENTS.md`; Cursor CLI also reads `CLAUDE.md`.

## 4. GitHub Copilot / VS Code
- `.github/copilot-instructions.md` — repo-wide (`md`, no fm required).
- `.github/instructions/*.instructions.md` (`md+fm`) — path-scoped; frontmatter **`applyTo`**
  (glob, e.g. `"**/*.py"`) + optional `name`, `description`.
- `.github/prompts/*.prompt.md` (`md+fm`) — reusable prompts; frontmatter `description`,
  `name`, `agent` (`ask`/`agent`/`plan`/custom; older `mode`), `model`, `tools`,
  `argument-hint`.
- `.github/agents/*.md`, `.github/chatmodes/*.chatmode.md` — custom agents / chat modes.
- `AGENTS.md` honored (both used if both present). VS Code gates via `chat.useAgentsMdFile`,
  `chat.useNestedAgentsMdFiles`, `chat.useClaudeMdFile`, `chat.instructionsFilesLocations`,
  `chat.promptFilesLocations`.

## 5. Windsurf (Codeium → "Devin Desktop")
- `.windsurf/rules/*.md` (current; `.devin/rules/` preferred going forward) — per-topic files,
  frontmatter `trigger` (`always_on`/`glob`/…) + `globs`. **≤12,000 chars/file.**
- Legacy `.windsurfrules` (root, plain text). Global `~/.codeium/windsurf/memories/
  global_rules.md` (**≤6,000 chars**, always on). Ignore: `.codeiumignore`. Reads `AGENTS.md`.

## 6. Aider
- `.aider.conf.yml` (`yaml`) — searched home → git root → cwd (last wins). Key: `read:` (list).
- `CONVENTIONS.md` (`md`, loaded read-only via `--read`/config `read:`; filename is convention).
- `.aiderignore` (gitignore-style), `.env` (git root; `AIDER_ENV_FILE` override).
- `.aider.model.settings.yml`, `.aider.model.metadata.json`. Reads `AGENTS.md`.

## 7. Cline
- `.clinerules` (single file) **or** `.clinerules/` dir (`md`/`txt`, combined; numeric-prefix
  ordering). Optional frontmatter `paths` (globs). Workflows: `.clinerules/workflows/*.md`
  (invoke `/name`). Ignore: `.clineignore`. Reads `~/.agents/AGENTS.md`.

## 8. Continue.dev
- `~/.continue/config.yaml` (current; legacy `config.json`, YAML wins).
- `.continue/rules/*.md` (`md+fm`: `name`, `description`, `globs`, `alwaysApply`); rules can
  also be inline in `config.yaml`. Assistants/models/MCP defined in `config.yaml` "blocks".

## 9. Gemini CLI (Google)
- `GEMINI.md` — hierarchical: `~/.gemini/GEMINI.md` (global) + workspace & parents,
  concatenated; just-in-time from tool-accessed dirs. Filename configurable via
  `context.fileName` in settings.json (string or array).
- `.gemini/settings.json` (`json`) — system/user/project scopes (project wins). Ignore:
  `.geminiignore`. Reads `AGENTS.md`.

## 10. OpenAI Codex (CLI / cloud)
- `AGENTS.md` (root + nested) primary. `~/.codex/config.toml` (`toml`; `CODEX_HOME` override),
  profiles `<name>.config.toml`, project `.codex/config.toml`, system `/etc/codex/config.toml`,
  managed `managed_config.toml` / `requirements.toml`. Global `~/.codex/AGENTS.md`.

## 11. Others (verify before hardcoding)
- **Amazon Q Developer** — `.amazonq/rules/*.md` (project rules; subdirs OK; no required fm).
- **Kiro** — `.kiro/steering/*.md` (`md+fm`): `inclusion` (`always`/`auto`/`fileMatch`/
  `manual`) + `fileMatchPattern`. `AGENTS.md` always included.
- **Roo Code** — `.roo/rules/` (recursive, alpha order) or `.roorules`; mode-specific
  `.roo/rules-{mode}/`. Reads `AGENTS.md`.
- **Zed** — `.rules` (or recognized alternates incl. `AGENTS.md`/`CLAUDE.md`/`GEMINI.md`);
  first match wins. Skills replaced the on-demand rules library in v1.4.0.

---

## 12. Ignore files (repo-level context scoping — all gitignore-syntax)
`.cursorignore`, `.cursorindexingignore`, `.codeiumignore`, `.aiderignore`, `.clineignore`,
`.geminiignore`. These define what an agent may *not* read — first-class context signals.

## 13. Cross-tool normalization cheatsheet
| Concept | Claude Code | Cursor | Copilot | Windsurf | Continue | Kiro |
|---|---|---|---|---|---|---|
| Always apply | (no `paths`) | `alwaysApply:true` | (repo-wide file) | `trigger:always_on` | `alwaysApply:true` | `inclusion:always` |
| Glob-scoped | `paths` | `globs` | `applyTo` | `trigger:glob`+`globs` | `globs` | `fileMatchPattern` |
| Model-requested | (skill `description`) | Agent Requested (`description`) | — | model_decision | `description`+`alwaysApply:false` | `inclusion:auto` |
| Manual | user-invocable skill/cmd | `@rule` | prompt file | manual | — | `inclusion:manual` |

This table **is** the normalizer's core mapping (see `RESEARCH_PLAN.md` §6.4 activation model).
