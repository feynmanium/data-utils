# `clip` — Research & Design Plan

**A Claude Code CLI tool for extracting "context engineering" from any repo(s)**

Status: Draft research plan · Date: 2026-07-01 · Owner: TBD

---

## 1. TL;DR

`clip` is a tool that scans one or many git repositories and **extracts, normalizes,
catalogs, and (optionally) analyzes the "context engineering" artifacts** they contain —
the files people write to steer AI coding agents: `CLAUDE.md`, `AGENTS.md`,
`.cursor/rules/*.mdc`, Claude Code skills/subagents/hooks, `.mcp.json`, ignore files,
prompt files, and the equivalents from every other major agent tool.

The name works two ways:

- **verb** — *clip out* the context-engineering artifacts from a repo (like clipping an
  article), and
- **noun** — a **"clip"** is the portable, normalized bundle you get back: a self-describing
  package of everything an AI agent was told about that codebase.

It is delivered **as a Claude Code plugin** (skills + a subagent) wrapping a **fast,
deterministic, LLM-free core scanner**, with an optional **headless Agent-SDK analysis layer**
for pattern extraction and cross-repo synthesis.

---

## 2. Motivation & Problem Statement

Context engineering — the discipline of writing the instruction/rule/tool/memory files that
make agents effective — is now spread across **20+ tools and ~15 incompatible on-disk
conventions**. The knowledge is valuable but:

1. **Invisible.** A repo's "agent operating manual" is scattered across `CLAUDE.md`,
   `.claude/`, `.cursor/rules/`, `.github/`, `.mcp.json`, ignore files, etc. There is no
   single command that answers *"what has this repo told its agents?"*
2. **Non-portable.** Moving from Cursor to Claude Code (or standardizing a monorepo) means
   hand-translating `globs`→`applyTo`→`paths` frontmatter and re-homing files.
3. **Non-reusable.** Good skills, subagents, and rules written in one repo can't easily be
   harvested into a personal/org library.
4. **Un-auditable.** Security/governance teams have no way to inventory what instructions,
   hooks (which can run shell commands), and MCP servers (which grant tool access) a repo
   ships — across a whole org.
5. **Un-learnable.** You can't easily study how the best open-source repos do context
   engineering, because there's no extractor that pulls just those artifacts out at scale.

`clip` turns that scattered, tool-specific mess into a **single normalized model** you can
inventory, diff, migrate, reuse, audit, and learn from.

---

## 3. Goals & Non-Goals

### Goals
- **G1 — Discover** every known context-engineering artifact in a repo, across all major
  tools, including nested/monorepo hierarchies.
- **G2 — Parse & normalize** each artifact into one schema (source tool, kind, scope,
  activation rules, body, provenance) regardless of its native format (MD, MD+frontmatter,
  JSON, YAML, TOML).
- **G3 — Emit** the result as (a) a human report, (b) machine JSON, and (c) a portable
  "clip bundle" directory/archive.
- **G4 — Scale to many repos** — point `clip` at a list of repos / an org / a directory of
  clones and get a combined catalog.
- **G5 — Migrate/convert** artifacts between tool dialects (e.g. Cursor `.mdc` → Claude Code
  skill or `CLAUDE.md`), best-effort.
- **G6 — Analyze (optional, LLM-backed)** — summarize patterns, cluster reusable skills,
  flag risky hooks/MCP servers, recommend improvements.
- **G7 — Ship inside the Claude Code ecosystem** — usable as `/clip:extract` in an
  interactive session and as `claude -p`/CLI in CI.

### Non-Goals
- **N1** — Not a linter for *code* quality; it only reasons about agent-context artifacts.
- **N2** — Not a runtime; it never executes discovered hooks or MCP servers (it *reports* them).
- **N3** — Not a generic secret scanner (but it will flag obvious secrets inside extracted
  configs, since `.mcp.json`/`.env` often carry tokens — see §11).
- **N4** — v1 does not fetch remote MCP servers or resolve `@import` chains across the network.

---

## 4. Users & Use Cases

| Persona | Use case | Command shape |
|---|---|---|
| Agent-tooling engineer | Audit *my* repo's context surface before a release | `clip extract .` |
| Developer switching tools | Convert my Cursor rules into Claude Code skills | `clip convert . --to claude-code` |
| Platform/DevEx team | Build an org-wide catalog of skills/agents/hooks | `clip extract --repos repos.txt --catalog` |
| Security/governance | Inventory every hook + MCP server across the org | `clip audit --repos org/* --risk` |
| Learner / researcher | Extract context-engineering patterns from top OSS repos | `clip extract --repos stars.txt --analyze` |
| Prompt/library curator | Harvest reusable skills into a personal library | `clip extract . --emit clip-bundle` |

---

## 5. Background: the Artifact Landscape (grounding)

The full verified inventory lives in **[`ARTIFACT_CATALOG.md`](./ARTIFACT_CATALOG.md)**. The
key design-relevant facts:

- **Two dominant file shapes:** (a) *plain-markdown* instruction files (`CLAUDE.md`,
  `AGENTS.md`, `.github/copilot-instructions.md`, `.windsurfrules`) and (b)
  *markdown-with-YAML-frontmatter* rule/skill/command files (`.cursor/rules/*.mdc`,
  `.github/instructions/*.instructions.md`, `.claude/skills/*/SKILL.md`,
  `.claude/agents/*.md`).
- **Three config-file formats:** JSON (Claude `settings.json`/`.mcp.json`, Gemini), YAML
  (Aider, Continue), TOML (Codex).
- **Frontmatter is dialect-specific.** The same concept ("apply this rule to these files")
  is spelled `globs`+`alwaysApply` (Cursor), `applyTo` (Copilot), `paths` (Claude Code
  rules/skills, Cline), `trigger`/`globs` (Windsurf), `globs`+`alwaysApply` (Continue),
  `inclusion`+`fileMatchPattern` (Kiro). **The normalizer must map all of these to one
  internal activation model.**
- **Hierarchy is universal.** `CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, `.cursor/rules`,
  `.claude/skills`, etc. all support nested discovery — *scan the whole tree, closest-wins.*
- **`AGENTS.md` is the convergence point** — read natively by ~20 tools (Codex, Cursor,
  Copilot, Gemini CLI, Aider, Windsurf, Zed, Jules, Factory, RooCode, …). Claude Code is the
  notable exception: it uses `CLAUDE.md` and *imports* `AGENTS.md` via `@AGENTS.md`. Treat
  `AGENTS.md` as the primary cross-tool signal.
- **Claude Code is the richest surface**: memory (`CLAUDE.md` at managed/user/project/local/
  nested scopes + `@imports`), `.claude/rules/`, skills, subagents, legacy commands, hooks
  (30+ events, can run shell), output styles, plugins/marketplaces, and MCP.

---

## 6. Architecture

### 6.1 Design principles
1. **Deterministic core, optional intelligence.** Discovery + parsing + normalization must
   be **fast, offline, and reproducible** with *no* LLM call. The LLM layer is an *opt-in*
   enrichment, never a dependency for the base inventory.
2. **Format-agnostic parsing.** One content-type inference path handles MD/JSON/YAML/TOML/XML.
3. **One normalized model** (`Artifact`) that every dialect maps into.
4. **Provenance everywhere.** Every extracted artifact records its source repo, path, tool,
   scope, and raw bytes hash so results are auditable and diffable.
5. **Read-only & safe.** Never execute discovered hooks/servers; treat all repo content as
   untrusted input.

### 6.2 High-level pipeline

```mermaid
flowchart LR
    A[Repo source<br/>local path · git URL · repo list] --> B[Discovery<br/>tree walk + matcher registry]
    B --> C[Extraction<br/>read raw bytes + hash]
    C --> D[Parsing<br/>MD / frontmatter / JSON / YAML / TOML]
    D --> E[Normalization<br/>dialect -> Artifact schema]
    E --> F{Outputs}
    F --> F1[Report<br/>markdown/TTY]
    F --> F2[JSON catalog]
    F --> F3[Clip bundle<br/>portable dir/tar]
    E -. optional .-> G[Analyze layer<br/>Agent SDK / claude -p]
    E -. optional .-> H[Convert<br/>dialect A -> dialect B]
    G --> F
    H --> F3
```

### 6.3 Components

1. **Source resolver** — accepts a local path, a git URL (shallow-clone to temp), or a
   repo-list file / glob; yields a set of working trees. Multi-repo is just a loop with a
   shared catalog sink.
2. **Discovery engine** — walks the tree (respecting `.gitignore`) and matches paths against
   a **matcher registry**: a declarative table of `{tool, kind, path-pattern, format}` rules
   (the catalog in §5 encoded as data). Handles nested/monorepo cases by walking to repo root.
3. **Extractor** — reads raw bytes, records `sha256` + size + mtime, short-circuits binaries.
4. **Parser** — content-type inference then decode:
   - markdown → split frontmatter (YAML) from body;
   - `.json/.yaml/.toml` → structured map;
   - resolves Claude `@imports` (local only, ≤4 hops) and marks unresolved ones.
5. **Normalizer** — per-dialect adapters map native fields onto the `Artifact` schema
   (§6.4), especially the **activation model** (always / glob-scoped / model-requested /
   manual). This is where `globs`/`applyTo`/`paths`/`trigger` converge.
6. **Emitters** — report, JSON, and clip-bundle writers.
7. **Converter (§9)** — `Artifact` → target dialect serializer.
8. **Analyzer (§8)** — optional LLM enrichment via the Agent SDK / headless CLI.

### 6.4 The normalized `Artifact` model

```jsonc
{
  "id": "sha256:…",                 // stable hash of (repo, path, bytes)
  "repo": "github.com/org/name",    // provenance
  "path": ".cursor/rules/api.mdc",
  "tool": "cursor",                 // claude-code|cursor|copilot|windsurf|aider|
                                    //   cline|continue|gemini|codex|amazonq|roo|zed|generic
  "kind": "rule",                   // memory|rule|skill|subagent|command|hook|
                                    //   mcp-server|output-style|prompt|ignore|config|plugin
  "scope": "project",              // managed|user|project|local|nested
  "activation": {                   // NORMALIZED across dialects
    "mode": "glob",                //   always|glob|model-requested|manual|path-scoped
    "globs": ["src/api/**"],       //   from globs/applyTo/paths/fileMatchPattern
    "description": "API rules"      //   used by model-requested mode
  },
  "format": "md+frontmatter",       // md|md+frontmatter|json|yaml|toml
  "frontmatter": { "...": "raw" },  // original, unmodified
  "body": "…",                      // markdown/instruction text
  "data": { "...": "…" },           // parsed structured config (for json/yaml/toml)
  "references": ["@AGENTS.md"],      // imports / linked supporting files
  "risk": { "runs_shell": true, "grants_tools": ["Bash"], "secrets": [] },
  "raw_sha256": "…", "bytes": 1234
}
```

### 6.5 Build & packaging — **recommended: hybrid**

| Layer | What | Why |
|---|---|---|
| **Core scanner** | Standalone binary/library (deterministic, offline) | Fast, testable, CI-friendly, no API key needed for inventory. |
| **Claude Code plugin** | `.claude-plugin/plugin.json` bundling skills + a subagent that shells out to the core | Interactive `/clip:extract`, `/clip:convert`, marketplace distribution. |
| **Headless analysis** | `claude -p --bare --output-format json` (or Agent SDK) invoked *by* the tool | Pattern extraction / cross-repo synthesis when the user opts in. |

This keeps the base tool usable by anyone (no LLM), while making the intelligent features
first-class Claude Code citizens.

**Implementation-language note (this repo).** The `data-utils` packages already provide the
core scanner primitives, so building `clip`'s core here in Go is a natural fit:
- `io.InferDataContentType` / `io.ReadAll` → the **content-type inference + parse** step
  (already handles JSON/YAML/TOML/XML).
- `manip.Merge` (+ diff/patch) → **merging** hierarchical/nested configs and producing
  **migration diffs** for the converter.
- `visit` (tree/context walking) → the **discovery** tree walk.

If distribution-as-plugin weight matters more than reuse, a TypeScript/Python core aligns
more tightly with the Agent SDK; but the Go core + thin plugin wrapper is the lower-risk
path given what already exists in this repo.

---

## 7. Command / UX Design

```
clip extract  <path|url> [flags]     # discover + parse + emit (the default verb)
clip catalog  --repos <file|glob>     # multi-repo aggregate catalog
clip convert  <path> --to <tool>      # migrate artifacts between dialects
clip audit    <path> [--risk]         # security/governance inventory (hooks, MCP, secrets)
clip analyze  <path> [--depth N]      # LLM-backed pattern analysis (opt-in)
clip diff     <a> <b>                 # diff two repos' context engineering
```

Common flags: `--emit report|json|clip-bundle` (repeatable), `--tools claude-code,cursor,…`
(filter), `--kinds skill,rule,hook`, `--include-nested/--root-only`, `--out <dir>`,
`--redact-secrets` (default on), `--no-llm` (hard-disable analysis).

**As a Claude Code skill** (`/clip:extract`): the skill's `SKILL.md` restricts
`allowed-tools: Read Grep Glob Bash(clip *)`, runs the core binary, and hands the JSON to the
model for a readable summary — progressive disclosure keeps the skill body small.

**The "clip bundle"** (`--emit clip-bundle`) is a portable directory:
```
myrepo.clip/
├── clip.json            # manifest: source, commit, counts, tool breakdown
├── artifacts/           # normalized artifacts, one file each
├── originals/           # verbatim copies (provenance)
└── REPORT.md            # human summary
```

---

## 8. Optional LLM-Analysis Layer

Runs only on `clip analyze`/`--analyze`, via headless Claude Code (`claude -p --bare
--output-format json --json-schema …`) or the Agent SDK. Candidate tasks:

- **Summarize** each repo's context strategy in a paragraph.
- **Cluster & dedupe** reusable skills/subagents across repos ("you have 4 near-identical
  test-runner skills").
- **Quality/altitude review** of instruction files (too vague? contradictory? stale paths?).
- **Risk narrative** for hooks/MCP servers (what could this hook actually do?).
- **Improvement suggestions** and **cross-tool gap analysis** (has Cursor rules but no
  `AGENTS.md`, etc.).

Design rule: the analyzer consumes the **normalized JSON**, never raw repos, so it's cheap,
deterministic-in, and the deterministic layer remains the source of truth.

---

## 9. Migration / Conversion

`clip convert <path> --to claude-code` maps the normalized `Artifact` set into a target
dialect. Highest-value, well-defined mappings:

| From | To | Mapping notes |
|---|---|---|
| Cursor `.mdc` (`globs`/`alwaysApply`) | Claude Code `.claude/rules/*.md` (`paths`) | `globs`→`paths`; `alwaysApply:true`→no `paths`. |
| Copilot `*.instructions.md` (`applyTo`) | Claude Code rule (`paths`) | `applyTo` glob → `paths`. |
| `AGENTS.md` | Claude Code | emit `@AGENTS.md` import in `CLAUDE.md` (Claude Code convention) or symlink. |
| Any instruction file | `AGENTS.md` | plain-markdown lowest common denominator. |

Conversions are **best-effort and lossy**; the converter emits a `MIGRATION.md` noting every
field it couldn't translate. `manip.diff` powers a `--dry-run` preview.

---

## 10. Implementation Roadmap

| Phase | Deliverable | Scope |
|---|---|---|
| **P0 — Spike** | Matcher registry + discovery over a local path | Encode §5 catalog as data; list artifacts with tool/kind/scope. No parsing. |
| **P1 — Core extract** | `clip extract .` → JSON + report | Parsing, frontmatter split, `Artifact` schema, nested discovery, `@import` resolution. |
| **P2 — Normalize + bundle** | Activation-model normalizer, `--emit clip-bundle` | The dialect→`Artifact` adapters; portable bundle. |
| **P3 — Multi-repo + audit** | `clip catalog`, `clip audit --risk` | Source resolver (git clone), org-scale catalog, hook/MCP/secret flagging. |
| **P4 — Plugin** | Claude Code plugin (`/clip:extract`, subagent) | `plugin.json`, `SKILL.md`, subagent; marketplace-ready. |
| **P5 — Convert** | `clip convert --to` | Dialect serializers + `MIGRATION.md`. |
| **P6 — Analyze** | `clip analyze` via headless/Agent SDK | Opt-in LLM enrichment, cross-repo clustering. |

Each phase is independently shippable; P0–P2 deliver the core value with zero LLM dependency.

---

## 11. Risks & Open Questions

- **R1 — Format drift.** These conventions change fast (Windsurf→Devin rebrand;
  commands→skills merge; Continue JSON→YAML). *Mitigation:* the matcher registry is **data,
  not code**, and versioned; add a periodic re-verification job against official docs.
- **R2 — Secrets in configs.** `.mcp.json`, `.env`, and hook definitions frequently embed
  tokens. *Mitigation:* redact-by-default in emitted bundles; `clip audit` flags likely
  secrets; never copy `.env` verbatim into a shared bundle without `--include-secrets`.
- **R3 — Untrusted input / prompt injection.** Extracted instruction files may contain
  adversarial text; the analyzer must treat them as **data**, not instructions (wrap in a
  clearly delimited "untrusted content" envelope).
- **R4 — Nested-discovery correctness.** Tools differ on how far up/down they walk and
  closest-wins semantics; get this right per-dialect or the inventory misrepresents what an
  agent actually sees.
- **R5 — Lossy conversion expectations.** Users may expect perfect migration; the tool must
  be explicit about what it drops.
- **Open questions:** (a) Should clip bundles be a shareable/importable format with a spec of
  their own? (b) Do we index *history* (git log of context files) to show how a repo's
  context engineering evolved? (c) Scope of `clip audit` risk scoring — advisory only, or
  policy-gate for CI?

---

## 12. Success Criteria

- On a repo with mixed tooling, `clip extract` finds **≥95%** of artifacts a human reviewer
  would list, with correct tool/kind/scope, in **<2s** for a typical repo (no LLM).
- `clip catalog` runs over **100+ repos** and produces one deduped, queryable catalog.
- `clip convert` round-trips the common Cursor↔Claude Code rule cases with a complete,
  honest `MIGRATION.md`.
- The plugin installs from a marketplace and `/clip:extract` works in an interactive session.

---

## 13. References

- Verified artifact inventory & sources: [`ARTIFACT_CATALOG.md`](./ARTIFACT_CATALOG.md).
- Claude Code docs: plugins, skills, sub-agents, hooks, MCP, headless, Agent SDK
  (`code.claude.com/docs`).
- `AGENTS.md` spec (`agents.md`; Linux Foundation / Agentic AI Foundation).
- This repo's reusable primitives: `io` (content-type inference/parse), `manip`
  (merge/diff/patch), `visit` (tree walking).
