# Changelog

OpsForge Academy follows semantic versioning: `v0.x` until M2's parity, then `v1.0.0`. Each release states the
OpsForge range it supports (its API contract: `academy/contract/PINNED`). History before this repository existed
(M0, spike S6, M1, Phase 11 split steps 1-5) is in OpsForge's `docs/PLAN.md`, Phase 11.

## Unreleased

- **Kubernetes Fundamentals complete (2026-12-13):** Course 1 of the Kubernetes track now follows its syllabus:
  7 sections, 20 lectures, 6 quizzes (the final draws 25 of 40, pass 70 %), 9 labs (6 new: Meet your cluster,
  First objects, Debug a crashing pod, Init containers, Roll out and roll back, Expose and discover) and 5 manifest
  challenges (First pod, Sidecar logger, Zero-downtime rollout, Find me by name, The wrong selector). Lab steps
  carry a hidden `solution` (OpsForge steps, faults refused, never shown) that `TestThePacksLabs` replays on the
  live lab: each check must fail before its solution and pass after, and the output is logged to check the texts
  (`internal/livelab` makes the live-lab test packages take turns). **Verified on the live lab**, each section
  after its last change: labs (replay, the "before" probes waiting out their timeouts) Meet your cluster 4 s, First
  objects 351 s, Debug a crashing pod 188 s, Init containers 128 s, Roll out and roll back 418 s, Expose and
  discover 206 s; challenges accepted in 20-49 s (ready in 1-4 s), every starter refused (`wrong_answer`, or
  `invalid_manifest` for The wrong selector); `verify` green after each section, 0 sandboxes left. The live runs
  corrected eight claims in the texts (`logs --previous`, the real `describe` output, exit code 127, a Service
  without endpoints refuses rather than times out, the pods' search domains, `kube-public`, the terminal's
  namespace beating the kubeconfig context, a rolled-back pod lingering). The zero-downtime test was checked to
  catch a dip (a readiness probe with `maxUnavailable: 1` gives 2 ready, the solution 3).

- **Manifest challenges graded (2026-12-12):** Kubernetes challenges (the default kind) are judged on OpsForge,
  deterministically (no agent). A guard refuses what a learner may not submit before any sandbox exists
  (cluster-scoped kinds, `metadata.namespace`, non-ClusterIP Services, Ingress, cross-namespace bindings, files the
  challenge does not name, over 64 KiB); every sandbox is capped (Pod Security `baseline`, LimitRange and
  ResourceQuota `academy-cap`). Run = a server dry run per file with kubectl's words; Submit = apply, wait until
  ready within `time_limit` (else the pods and events), then each test's action and probe. Verdicts `accepted`,
  `wrong_answer`, `invalid_manifest`, `time_limit_exceeded`, `error` (not recorded). Learner files are applied as a
  ServiceAccount that is only the namespace's admin (the API server, not the guard, is the boundary: the final
  review found YAML merge keys and `items` lists that slipped a ClusterRoleBinding past the guard, and a Role that
  could relabel its namespace; all closed, the account checked live); CPU and ephemeral storage are capped; one
  run or submission per learner at a time. Challenges get `setup` and
  `provided/` files (shown read-only), submissions keep their files (migration 00003), and hints work for both kinds
  with the labs' XP rule (`POST .../hints`; the opened texts come back with the item). Needs OpsForge 1.3.0
  (contract minor 3: named run steps return their output; `MinMinor` 3). The web page runs on the API (no mock
  left); e2e covers Run, an invalid submission, an accepted one and the solution on the fake OpsForge. **Verified on
  the live lab** (`TestThePacksManifestChallenges`, the demo's `first-pod` and `find-me`): Run 7-15 s, an accepted
  Submit 16-19 s (ready in 3-7 s), a refused one 7-12 s; both starters `invalid_manifest`; a privileged pod refused
  by Pod Security; 0 sandboxes left; `make check` green against the real API.

- **The OpsForge look, just courses (2026-12-06, web only):** the OpsForge logo (a V of two lightning bolts, traced
  to SVG from the portfolio) is the header mark and the favicon, and its two hues are the palette: spark cyan for
  what works and what you can act on, crimson for what breaks; night navy, dark by default (light and system
  remain), Chakra Petch headings. Course covers are posters of what each course is about (a cluster losing a region, a
  link cut and routed around, brackets matched by a stack), the logo's rays for any other course. The site is its courses: home,
  roadmap, practice and profile are gone (`/` goes to `/courses`), and no XP, streak, level, badge or progress is
  shown; the API still records them (`/progress`, `/badges` unchanged). The lab map is React Flow (`@xyflow/react`
  13, read-only, refits on resize, a link list for screen readers) and every future graph goes through the same
  `components/flow`. Measured on the built bundle: up-front JS 140 KB gzip (was 142 KB; entry 128.7 KB, React Flow
  in its own `lab-map` chunk, 87.2 KB, loaded with the lab map), entry CSS 32.6 KB gzip; 96 web tests, 20 e2e. Merged into master on 2026-12-13
  with the manifest grading: a challenge's reference solution is open at any time for both kinds (a manifest
  challenge's files, a coding challenge's per language), so `/problems/solution-locked` is gone.

- **Coding challenges (2026-10-29):** LeetCode-style problems (`kind: code`): one function in Python, JavaScript or
  Go, judged on sample and hidden cases in a pod on the lab through OpsForge's `program` step (contract minor 2,
  OpsForge 1.2.0 or later: `MinMinor` raised). Run (examples) and Submit (every case, recorded, XP once, completes
  the item); verdicts, the failing case, the program's output, the reference solution once accepted. Course
  *Data structures and algorithms* with Two Sum, Valid Parentheses and Merge Intervals; every reference solution
  passes in all three languages through the real harnesses (host interpreters). **Not run on the live lab yet.**

- **Lab tutor (2026-10-27, spike):** a Tutor tab in the lab view talks with a coding agent the learner already has
  on this machine (Claude Code and Codex through Zed's ACP adapters, pinned and fetched by npx; Gemini CLI natively),
  over the Agent Client Protocol (`internal/tutor`, adapter `internal/tutor/acp` on `coder/acp-go-sdk` 0.13.5). The
  agent sees the attempt only through Academy's MCP server (`/mcp`, `modelcontextprotocol/go-sdk` 1.8.0, bearer token
  per conversation; `academy mcp-proxy` for stdio-only agents): `lab_attempt` (steps as the page shows them, hints
  opened, never probes or solutions), `lab_state`, `terminal_output` (the terminal's replay, plain text). Every other
  permission is refused and shown as such. A failed check offers **Ask the tutor why** (the step and what the check
  measured). API: `/api/v1/tutor/{agents,conversations}`, SSE `tutor` events. Conversations are in memory, one per
  learner, closed after 30 min idle and at shutdown (the agent's process group stopped, its directory removed).
  Verified: Go and web tests (fake ACP agent process, scripted agent calling the tools over HTTP, the stdio proxy);
  a smoke run of the built binary with a stand-in agent through `mcp-proxy` (tools answered, `${ns}` resolved, a
  shell permission refused, no process or directory left). **Not yet run with a real agent** (Claude Code, Codex,
  Gemini): their tool-call titles decide what `Permit` lets through.

- **PostgreSQL (2026-10-26, split step 8):** the platform's database is PostgreSQL; no SQLite left but the reader of
  Phase 10's `labs.db`. `make db` runs it in Docker (`academy-pg`, `postgres:16-alpine`, 127.0.0.1:5433, volume
  `academy-pg`); `--db` is now `--database` / `ACADEMY_DATABASE_URL` (created if missing). The 11 SQLite migrations
  are one baseline (`timestamptz`, identity ids, booleans, `jsonb` documents; the attempts' `workspace` column is now
  `sandbox`); module adapters moved to `internal/<module>/postgres` (sqlc's `postgresql` engine, database/sql over
  pgx/v5). Tests run on a database each, cloned from a migrated template (`pgtest`); CI has a Postgres service; e2e
  uses `academy_e2e` (`cmd/dbreset` drops it first). Documents are compared as JSON values (`catalog.SameJSON`): jsonb
  normalizes them. Acceptance (2026-10-26): `make check` and `make e2e` (16/16) green on PostgreSQL;
  `migrate-legacy` from Phase 10's `labs.db` gives 9 attempts, 62 events and 6 awards, then nothing the second time,
  and Academy reads 800 XP and 6/6 badges, as on SQLite; importing the packs twice writes nothing; the six core labs
  passed live again (16, 8, 24, 5, 18, 174 s), no sandbox left, `verify` green. Academy 23-26 MiB RSS, PostgreSQL
  20 MiB idle, 58 MiB after the run. Your SQLite `academy.db` (data folder) is no longer read.

## 0.1.0 (2026-10-26)

The first release: M0 and M1 (in OpsForge's `docs/PLAN.md`), its own repository, and every lab attempt in an
OpsForge sandbox. **Supports OpsForge 1.0.x and later 1.x** (contract 1, minor 0 or more; `academy/contract/PINNED`:
`v1.0.0`).

- **Sandboxes (2026-10-26, split step 7):** every lab attempt runs in an OpsForge sandbox (contract pinned at
  OpsForge `v1.0.0`). `labsession` takes one `Sandboxes` port (`Create`/`Await`/`Probe`/`Reset`/`Delete`) instead of
  `Run`/`Probe`/`Heal` on a namespace and workspace it named; OpsForge checks the lab's requirements (409s →
  `lab-down`, `lab-busy`, `lab-unavailable` with what is missing) and cleans up. The attempt's workspace is its
  sandbox (files and terminal under `/v1/sandboxes/{id}/`), so its files go with it; `POST /api/v1/terminals` now
  requires `workspace`. Packs write `opsforge ...` (steps run in the workspace with it on the PATH), which changes
  the content hash of five core labs and the demo pack's lab and challenge: passes of those show as updated.
  Acceptance (live, 2026-10-26): the six core labs passed through Academy's API, every command typed into the
  attempt's terminal (Academy's WebSocket → the sandbox's shell), Academy talking only HTTP to `opsforge api serve`:
  one sandbox per attempt, none (and no `sb-*` or `lab` namespace) left after any, `verify` green. Times: 16, 8, 24,
  5, 20 and 127 s (losing-a-site waits for the eviction); Academy 26 MiB RSS, OpsForge's API 43 MiB. Every lab's
  sandbox requires `faults`: some labs have the learner break links in the terminal, and Phase 10 healed after every
  lab.

- **Own repository (2026-10-26, split step 6):** moved out of OpsForge with `academy/`, `web/`, `labs/` and
  `docs/` (was OpsForge's `docs/courses/`). Go module `github.com/IhebBelhadj/opsforge-academy/academy`. OpsForge is
  reached only over its API. Measured: `make check` green, `make e2e` 16/16.
- **Disconnected from OpsForge's checkout (2026-10-26):** Academy and OpsForge share no files and may run on
  different machines. `OPSFORGE_DIR` and `scripts/with-opsforge-api.sh` are gone: the integration tests and the pack
  compile use the API named by `ACADEMY_OPSFORGE_URL`/`ACADEMY_OPSFORGE_TOKEN_FILE` (else they skip / compile against
  the fake, `scripts/with-opsforge.sh`); `make contract-update` fetches OpsForge's `contract/` from its git repository
  (`OPSFORGE_REPO`, `OPSFORGE_REF`) and `PINNED` records commit and checksum (`contract-check` is offline). New
  `--opsforge-ca-file` (`ACADEMY_OPSFORGE_CA_FILE`) trusts a self-signed OpsForge certificate, for calls and
  terminals. CI runs OpsForge's API as a service outside this checkout.
- Next: sandboxes (split step 7), PostgreSQL (step 8), then M2.
