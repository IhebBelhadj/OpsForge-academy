# Manifest Challenge Grading Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Kubernetes (manifest) challenges are graded for real: Run = server dry-run, Submit = applied in a throwaway
OpsForge sandbox and tested by the challenge's probes, recorded with XP and hints like code challenges.

**Architecture:** OpsForge returns named `run` steps' output (contract minor 3). Academy's `internal/challenge` gets
a second judge, by kind: a pure guard and step builders (`manifest.go`), the service runs them on one sandbox per
Run/Submit, a new migration stores files and opened hints, the API accepts files, the web view drops its mock.

**Tech Stack:** Python (OpsForge `opsforge` script, pytest), Go 1.27 (oapi-codegen, sqlc, goose, `gopkg.in/yaml.v3`),
React 19 + TanStack Query + MSW, Playwright.

**Spec:** `docs/superpowers/specs/2026-12-12-manifest-challenge-grading-design.md`

## Global Constraints

- No Claude `Co-Authored-By` line in any commit or tag (user's rule). Messages `feat(<scope>): <message>`.
- OpsForge is changed only in `../opsforge` and reached by Academy only through the pinned contract
  (`make contract-update OPSFORGE_REPO=/home/iheb/projects/OpsForge/opsforge OPSFORGE_REF=v1.3.0`; a relative repo
  path fails).
- Contract-first in Academy: `academy/api/openapi.yaml`, then `make gen`, then tests, then handlers; generated files
  committed; httpapi's TestMain needs a contract test for every documented response.
- Content hashes of existing content must not change: new challenge keys (`setup`, `provided`) are added to the
  compiled document only when present.
- Learner files: no `metadata.namespace`; allowed kinds only (spec §2); Services `ClusterIP` only; no `Ingress`;
  `RoleBinding` to a `Role` only; ≤ 64 KiB per file; names within the challenge's `files`; no object named
  `academy-cap`; no object with a provided object's kind and name.
- Sandbox cap (setup, before the challenge's own setup): namespace label `pod-security.kubernetes.io/enforce=baseline`;
  LimitRange `academy-cap` (container default limits memory 128Mi cpu 250m, default requests memory 32Mi cpu 25m, max
  memory 256Mi); ResourceQuota `academy-cap` (`pods: 8`, `limits.memory: 512Mi`, `requests.memory: 256Mi`,
  `services: 6`, `persistentvolumeclaims: 2`).
- Verdicts for manifests: `accepted`, `wrong_answer`, `invalid_manifest`, `time_limit_exceeded`, `error` (`error` not
  recorded). Manifest `time_limit` ≤ 300 s (default stays 120 s).
- Hidden: test probe/action steps, setup steps, solution (until accepted) and hint texts (until opened) never reach
  the browser.
- Hint XP = `labsession.PassXP(xp, hintsOpened, pack hint_penalty)`, for code and manifest challenges, applied to the
  first accepted submission.

## Review Focus

- A manifest file with several `---` documents, an empty document, or only comments: every real document is guarded;
  empty ones are skipped, a file with none is `invalid_manifest` ("no object in pod.yaml").
- A learner object named like a provided one or `academy-cap` (e.g. their own `ResourceQuota academy-cap`): refused
  before any sandbox.
- kubectl's error text reaches the learner on a bad apply (stderr): test in Task 1 and Task 5.
- The sandbox is deleted on every path (guard ok but apply fails, timeout, probe fails, OpsForge error mid-way,
  context cancelled).
- A code challenge after this change: same requests, same verdicts, same content hash (regression tests in Tasks 2, 5).

---

### Task 1: OpsForge: named `run` steps' output, contract minor 3, release 1.3.0

**Files (in `/home/iheb/projects/OpsForge/opsforge`):**
- Modify: `opsforge` (`ScenarioRun.shell` and the `kind == "run"` branch near line 2036; `VERSION` line 27)
- Modify: `lab/contract.py:16` (`CONTRACT_MINOR = 3`)
- Modify: `contract/toolchain.schema.json` (`runOutput.outputs` description), `contract/README.md` (Sandboxes bullet + table row 3 | 1.3.0)
- Modify: `contract/golden/run.golden.json`, `contract/golden/version.json` (regenerated)
- Test: `tests/test_api.py` (or the file holding `run` tests; follow `tests/test_program.py` for outputs)
- Modify: `CHANGELOG.md` (`## 1.3.0 (date)`), `CLAUDE.md` status line

**Interfaces:**
- Produces: `runOutput.outputs[<step name>]` for named `run` steps = stdout and stderr merged in order, last 64 KiB;
  `metrics.<name>.value` still from stdout only.

- [ ] **Step 1: Failing test** `test_run_step_output`: a `run` input with steps `{run: {cmd: "echo out; echo err >&2; echo 7"}, name: x}` and an unnamed `{run: {cmd: "echo hidden"}}`; assert `outputs == {"x": "out\nerr\n7\n"}` (order may interleave only as the shell writes it: assert both lines present and `metrics["x.value"] == 7`), and that the unnamed step adds nothing. Second test `test_run_step_output_capped`: a step printing 70 000 bytes keeps the last 65 536.
- [ ] **Step 2:** Run `python3 -m pytest -q tests -k run_step_output` → FAIL (`outputs` empty).
- [ ] **Step 3:** Make `shell` able to return stdout and the merged stream (e.g. `stderr=subprocess.STDOUT` into a second capture, or a `merged=True` flag returning `(code, stdout, merged)`); in the `run` branch store `self.outputs[name] = merged[-65536:]` when `name`. Bump `CONTRACT_MINOR = 3`, `VERSION = "1.3.0"`.
- [ ] **Step 4:** `OPSFORGE_UPDATE_GOLDEN=1 python3 -m pytest -q tests` then `python3 -m pytest -q tests` → all pass; `git diff contract/golden` shows only `x`'s output and the version.
- [ ] **Step 5:** README table row: `| 3 | 1.3.0 | Named run steps' output: runOutput.outputs gets each named run step's stdout and stderr (64 KiB), as for programs |`; CHANGELOG `## 1.3.0`; CLAUDE.md "Released v1.3.0".
- [ ] **Step 6: Commit and tag**
```bash
git add -A opsforge lab/contract.py contract tests CHANGELOG.md CLAUDE.md
git commit -m "feat(api): named run steps return their output (contract minor 3, 1.3.0)"
git tag -a v1.3.0 -m "OpsForge 1.3.0: contract 1.3 (run outputs)"
```
- [ ] **Step 7: Academy pin.** In `opsforge-academy`: `make contract-update OPSFORGE_REPO=/home/iheb/projects/OpsForge/opsforge OPSFORGE_REF=v1.3.0`; set `opsforgeapi.MinMinor = 3`, `MinRelease = "1.3.0"` (`academy/internal/opsforgeapi/client.go:31`); `opsforgefake` reports minor 3 if it hardcodes one. Run `cd academy && go test ./internal/opsforgeapi/... ./internal/challenge/...` → pass. Commit `feat(contract): pin OpsForge v1.3.0 (run outputs)`.

### Task 2: Compiler and pack schema: `setup`, `provided/`, solution files, time limit

**Files:**
- Modify: `academy/api/course.schema.json` (`manifestChallenge`: optional `setup` = `#/$defs/steps`, optional `provided` = object of strings)
- Modify: `academy/internal/compiler/packs.go:236-251` (read `base+"/provided"` with `r.files`, set `doc["provided"]` only when non-empty)
- Modify: `academy/internal/compiler/validate.go:401` (`challengeErrors`), `academy/internal/compiler/bundle.go:336-347` (entry keys)
- Modify: `academy/testdata/packs/demo/courses/k8s-intro/challenges/` (add one with `provided/` + `setup`), `academy/testdata/bundle.golden.json`
- Test: `academy/internal/compiler/*_test.go` (where `challengeErrors` cases live)

**Interfaces:**
- Produces: a manifest challenge's bundle entry gains `"setup": [steps]` (default `[]`) and `"provided": {name: content}`
  (default `{}`); `files`, `starter`, `solution`, `tests`, `time_limit_s` unchanged.

- [ ] **Step 1: Failing tests** (table cases on `challengeErrors` / a compile of a temp pack):
  - solution missing a file of `files` → error `"<at>solution/: pod.yaml is missing"`;
  - `time_limit: 301s` → `"<at>time_limit is at most 300s"`;
  - a `setup` with a fault step (`partition`) → error from the step checker (`NoFaults: true`);
  - a `provided/` file name also in `files` → `"<at>provided/pod.yaml is also a learner file"`;
  - `TestContentHashUnchanged`: compiling the existing demo `first-pod` gives the same `content_hash` as in
    `bundle.golden.json` before this task (copy the value into the test).
- [ ] **Step 2:** `cd academy && go test ./internal/compiler/` → FAIL.
- [ ] **Step 3:** Implement: schema keys; `provided` read in packs.go; validation above (`setup` checked with `p.steps(at+"setup: ", lab.StepSet{Steps: setup, NoFaults: true})`); entry keys `setup`, `provided` in bundle.go.
- [ ] **Step 4:** Add demo challenge `find-me` (provided `web.yaml` Deployment `web` with label `app: web`; learner file `svc.yaml`; setup `opsforge kubectl apply -f web.yaml`; test: `endpoints` count ≥ 1); `ACADEMY_UPDATE_GOLDEN=1 go test ./internal/compiler`, review the diff (only the new challenge and the new keys), then `go test ./internal/compiler/` → PASS.
- [ ] **Step 5:** Commit `feat(compiler): manifest challenges' setup, provided files and limits`.

### Task 3: Domain: the manifest definition, guard, steps and verdicts

**Files:**
- Create: `academy/internal/challenge/manifest.go`, `academy/internal/challenge/manifest_test.go`
- Modify: `academy/internal/challenge/domain.go` (`Decode`, verdict consts, `Result`)

**Interfaces:**
- Produces:
  - `const KindCode = "code"; KindManifest = "manifest"`; `const InvalidManifest = "invalid_manifest"`;
    `var ErrInvalidManifest = errors.New("the manifest cannot be accepted")`.
  - `Decode(doc []byte) (Def, error)` decodes both kinds (no `ErrNotACodeChallenge` for manifests); `Def` gains
    `Files []string`, `Needs []string`, `Setup []json.RawMessage`, `Provided map[string]string`,
    `Tests []Test`, `Hints []string`, `PackID string` (from the entry, filled by the service); `Def.IsManifest() bool`.
  - `type Test struct { Name string; Action []json.RawMessage; Probe lab.ProbeRequest }`.
  - `Guard(d Def, files map[string]string) error` → `nil` or an error wrapping `ErrInvalidManifest` with a learner-facing message.
  - `CapSteps() []json.RawMessage` (the cap of Global Constraints, as `run` steps of `opsforge kubectl apply -f -` heredocs or `create`/`label` commands; namespace via `${ns}`).
  - `DryRunSteps(d Def) []json.RawMessage` (step names `dry-0`, `dry-1`, … in `d.Files` order: `opsforge kubectl apply --dry-run=server -f <file>`).
  - `ApplySteps(d Def) []json.RawMessage` (one step `apply`: `opsforge kubectl apply -f f1 -f f2 …`).
  - `ReadySteps(d Def) []json.RawMessage` (one `wait_until` named `ready`, `timeout: "<time_limit_s>s"`; command: every Deployment/StatefulSet/DaemonSet in `${ns}` has `status.updatedReplicas == spec.replicas == status.readyReplicas` (DaemonSet: `numberReady == desiredNumberScheduled`) and every pod without a Job owner is Ready; the builder writes it with `opsforge kubectl get … -o jsonpath` and tests it live in Task 9).
  - `DiagnoseSteps() []json.RawMessage` (one step `diagnose`: `opsforge kubectl get pods -o wide; opsforge kubectl get events --sort-by=.lastTimestamp | tail -n 20`).
  - `type FileResult struct { Name string `json:"name"`; OK bool `json:"ok"`; Output string `json:"output"` }`;
    `type TestResult struct { Name string `json:"name"`; Status string `json:"status"` /* passed|failed|not_run */; Expectations []lab.Expectation `json:"expectations,omitempty"` }`;
    `Result` gains `Files []FileResult `json:"files,omitempty"`` and `Tests []TestResult `json:"tests,omitempty"``; `Language` tag becomes `json:"language,omitempty"`.
  - `JudgeDryRun(d Def, out lab.RunResult) Result`; `JudgeSubmit(d Def, s SubmitRun) Result` where
    `type SubmitRun struct { Apply lab.RunResult; Ready *lab.RunResult; Diagnose string; Probes []lab.ProbeResult; Failure string }` (Probes in test order, as far as they ran).

- [ ] **Step 1: Failing tests** in `manifest_test.go`:
  - `TestGuard` table: ok single doc; ok two docs with `---` and a trailing empty doc; `metadata.namespace: x` → message contains `"metadata.namespace"`; `kind: Namespace` → contains `"not allowed"`; `Service` `type: NodePort` → contains `"ClusterIP"`; `Ingress` refused; `RoleBinding` with `roleRef.kind: ClusterRole` refused; file name not in `d.Files` refused; 65 537-byte file refused; `ResourceQuota` named `academy-cap` refused; `Deployment web` when `Provided` has a `Deployment web` refused; comment-only file → `"no object in pod.yaml"`; missing `apiVersion` refused; all errors `errors.Is(err, ErrInvalidManifest)`.
  - `TestDecodeManifest`: the demo `first-pod` entry decodes with `IsManifest()`, 1 test, probe expect kept raw.
  - `TestJudgeDryRun`: metrics `dry-0.exit=0, dry-1.exit=1`, outputs `dry-1: "error: unknown field \"contaner\""` → verdict `invalid_manifest`, `Files[1].Output` has the text; all 0 → `accepted`.
  - `TestJudgeSubmit`: apply exit 1 → `invalid_manifest` with apply output in `Result.Output`; ready `ok=0` → `time_limit_exceeded`, `Output` = diagnose text, all tests `not_run`; second probe failed → `wrong_answer`, `Passed == 1`, tests `[passed, failed(expectations), not_run…]`; all passed → `accepted`, `Total == len(d.Tests)`; `Failure` set → `error`.
  - `TestStepsShape`: `DryRunSteps`/`ApplySteps`/`ReadySteps` JSON for a 2-file def matches expected names and timeout `"60s"`.
- [ ] **Step 2:** `go test ./internal/challenge/ -run 'Guard|Manifest|DryRun|Submit|StepsShape'` → FAIL (undefined).
- [ ] **Step 3:** Implement in `manifest.go` (YAML via `gopkg.in/yaml.v3` `Decoder` loop over documents); keep `domain.go`'s code path unchanged except `Decode` and the new fields.
- [ ] **Step 4:** `go test ./internal/challenge/` → PASS (old code-challenge tests included).
- [ ] **Step 5:** Commit `feat(challenge): the manifest judge (guard, steps, verdicts)`.

### Task 4: Storage: submitted files and opened hints

**Files:**
- Create: `academy/migrations/00003_manifest_challenges.sql`
- Modify: `academy/internal/challenge/postgres/queries.sql`, `repo.go`, `repo_test.go`; regenerate `*.gen.go` (`make gen`)
- Modify: `academy/internal/challenge/ports.go` (Repo), `domain.go` (`Submission.Files map[string]string`)

**Interfaces:**
- Produces: migration adds `challenge_submissions.files jsonb NULL` and
  `challenge_hints (user_id bigint REFERENCES users(id), course_id text, item_id text, n int, opened_at timestamptz, PRIMARY KEY (user_id, course_id, item_id, n))`;
  `Repo.OpenHint(ctx, user int64, course, item string, n int, at time.Time) error` (idempotent on the PK);
  `Repo.Hints(ctx, user int64, course, item string) (int, error)` (count opened).

- [ ] **Step 1: Failing tests** in `repo_test.go` (with `pgtest.URL(t)`): a manifest submission round-trips `Files` and `Language == "yaml"`, `Code == ""`; a code submission still round-trips with `Files == nil`; `OpenHint` twice for n=0 then n=1 → `Hints == 2`; other user/item → 0.
- [ ] **Step 2:** `go test ./internal/challenge/postgres/` → FAIL (needs `make db`, port 55433).
- [ ] **Step 3:** Migration (goose Up/Down), queries, `make gen`, repo methods.
- [ ] **Step 4:** `go test ./internal/challenge/postgres/ ./internal/platform/...` → PASS.
- [ ] **Step 5:** Commit `feat(challenge): store submitted files and opened hints (migration 00003)`.

### Task 5: Service: manifest Run/Submit, hints, XP

**Files:**
- Modify: `academy/internal/challenge/service.go`, `ports.go` (`Content` gains `Entry(ctx, kind catalog.Kind, key string) (catalog.Entry, error)`; `Sandboxes` gains `Probe(ctx, id string, req lab.ProbeRequest) (lab.ProbeResult, error)`)
- Modify: `academy/cmd/academy/app.go:305` only if the adapters' method sets need wiring (both already exist on `catalog.Service` and `opsforgeapi.Sandboxes`)
- Test: `academy/internal/challenge/service_test.go`

**Interfaces:**
- Consumes: Task 3's functions, Task 4's Repo methods.
- Produces:
  - `(*Service) RunFiles(ctx, user int64, course, item string, files map[string]string) (operations.Operation, error)`
  - `(*Service) SubmitFiles(ctx, user int64, course, item string, files map[string]string) (operations.Operation, error)`
  - `(*Service) OpenHint(ctx, user int64, course, item string) (n int, text string, err error)` (opens the next; `ErrNoMoreHints` when all open)
  - `(*Service) HintsOpened(ctx, user int64, course, item string) (int, error)`
  - New errors (`ErrInvalidManifest` is Task 3's): `ErrWrongKind` (files for a code challenge or code for a manifest one), `ErrNoMoreHints`.
  - Existing `Run`/`Submit` return `ErrWrongKind` for a manifest item (instead of `ErrNotACodeChallenge`).
  - Sandbox request for manifests: `Kind: "challenge"`, `Requires{Needs: d.Needs or ["k3s"]}`, `Namespace: true`,
    `Files: learner files + d.Provided`, `Setup: CapSteps() ++ d.Setup`, `ExpiresAfter: SandboxExpiry`.
  - Run: Guard (fail → operation not started, return `ErrInvalidManifest` so the API answers 422 at once), then Create, op: Await → `Act(DryRunSteps)` → `JudgeDryRun`.
  - Submit: Guard as above, then Create; op: Await → Act(Apply) → (ok) Act(Ready) → (not ok) Act(Diagnose) → else per test Act(test.Action) if any, Probe(test.Probe), stop at first failure → `JudgeSubmit` → record (`Language "yaml"`, `Files`), XP = `labsession.PassXP(d.XP, hints, penalty)` on the first accepted (penalty from the pack entry `hint_penalty`, default `labsession.DefaultHintPenalty`). Code submissions get the same hint-adjusted XP.
  - Sandbox deleted on every path (existing `defer` pattern in `judge`).

- [ ] **Step 1: Failing tests** with the existing fake sandboxes in `service_test.go` (extend it with `Probe` and a scripted list of `Act` results):
  - `TestManifestRunValid` / `TestManifestRunInvalid`: dry-run metrics → outcome verdicts; nothing recorded.
  - `TestManifestGuardRefusesBeforeSandbox`: `kind: Namespace` → `errors.Is(err, ErrInvalidManifest)`, zero `Create` calls.
  - `TestManifestSubmitAccepted`: apply ok, ready ok, 2 probes passed → one submission, `XP == d.XP`, event `challenge.accepted`, sandbox deleted, sandbox `Setup` starts with the cap steps and `Files` includes provided files.
  - `TestManifestSubmitWrongAnswer`, `TestManifestSubmitTimeLimit` (Diagnose called, its output in result), `TestManifestSubmitApplyFails`.
  - `TestManifestSubmitOpsForgeFails`: `Act` returns `lab.ErrBusy` mid-way → verdict `error`, not recorded, sandbox deleted.
  - `TestHintsReduceXP`: two hints opened with penalty 0.1, xp 100 → first accepted earns 80; second accepted earns 0; `OpenHint` past the last → `ErrNoMoreHints`.
  - `TestWrongKind`: `Submit` (code) on a manifest item and `SubmitFiles` on a code item → `ErrWrongKind`.
- [ ] **Step 2:** `go test ./internal/challenge/` → FAIL.
- [ ] **Step 3:** Implement (one `start` per kind; share Create/op/record).
- [ ] **Step 4:** `go test ./internal/challenge/... ./cmd/academy/...` → PASS.
- [ ] **Step 5:** Commit `feat(challenge): judge manifest challenges on OpsForge, hints for challenges`.

### Task 6: API: requests, outcomes, hints (contract-first)

**Files:**
- Modify: `academy/api/openapi.yaml` (schemas near lines 1325-1447; paths `runs`, `submissions`, new `hints`)
- Regenerate: `academy/internal/httpapi/api.gen.go`, `web/src/api/schema.d.ts` (`make gen`)
- Modify: `academy/internal/httpapi/challenges.go`, `content.go` (challenge view), `challenges_test.go`, `world_test.go` (golden catalogue gets the demo manifest challenges if not already there)

**Interfaces:**
- Produces (OpenAPI):
  - `ChallengeRequest: oneOf [CodeRequest, ManifestRequest]`; `ManifestRequest {files: object<string,string>}` (required, `additionalProperties: false`). Used by `runCode` and `submitCode` (operation ids kept).
  - `Verdict` enum + `invalid_manifest`.
  - `ChallengeOutcome`: `language` not required; new `files: FileResult[]` (`name, ok, output`), `tests: TestResult[]` (`name, status: passed|failed|not_run, expectations?: {metric, want, got, passed}[]`).
  - `Submission`: `code` not required, `language: SubmissionLanguage` (`python|javascript|go|yaml`), new `files`.
  - `ChallengeView`: new `provided: object<string,string>` (required, `{}` when none), `hints_opened: integer` (required).
  - `POST /api/v1/courses/{course}/items/{item}/hints` → 200 `{n, text}`; 409 `/problems/no-more-hints`; 404; 401/403 via `NoSession`/`Forbidden`.
  - Problems: 422 `/problems/invalid-manifest` (detail = guard message), 422 `/problems/wrong-request` (ErrWrongKind).
- Consumes: Task 5's methods; `Challenges` interface in `challenges.go` gains `RunFiles`, `SubmitFiles`, `OpenHint`, `HintsOpened`.

- [ ] **Step 1:** Edit `openapi.yaml`; `make gen` → builds fail where handlers changed (expected).
- [ ] **Step 2: Failing tests** in `challenges_test.go` (through `newWorld(t)`, `signIn`, `browser.send`): manifest run 202 → operation result has `files`; submit accepted (fake `Action`/`Probe` scripted) → submission listed with `language: "yaml"` and `files`; guard refusal → 422 `/problems/invalid-manifest`; code body to manifest item → 422 `/problems/wrong-request`; hints: 200 twice then 409; existing code-challenge tests unchanged and passing; item view has `provided` and `hints_opened`.
- [ ] **Step 3:** Handlers: decode the union (`req.Body.AsManifestRequest()` / `AsCodeRequest()`, choose by the presence of `files`), map new errors in `challengeProblem`, hint handler, view fields.
- [ ] **Step 4:** `go test ./internal/httpapi/` → PASS (TestMain's coverage rule included); `make academy-lint` clean.
- [ ] **Step 5:** Commit `feat(httpapi): manifest runs and submissions, challenge hints`.

### Task 7: Web: the manifest challenge view on the API

**Files:**
- Modify: `web/src/api/client.ts` (`actions.runCode`/`submitCode` accept `{files}` or add `runManifest`/`submitManifest`; `actions.openChallengeHint`; keys)
- Modify: `web/src/features/challenge/challenge-view.tsx` (`ManifestChallengeView`: remove the `setTimeout` mock and `@/mock` import)
- Modify: `web/src/test/server.ts` (MSW handlers for manifest run/submit/hints), `web/src/mock/` (drop what is no longer used)
- Test: `web/src/features/challenge/manifest-challenge.test.tsx` (new, modelled on `code-challenge.test.tsx`)

**Interfaces:**
- Consumes: Task 6's schema types from `schema.d.ts`.
- Behaviour: Run/Submit post the edited files, `awaitOperation`, then render: Run → per-file `ok` + `output` (mono);
  Submit → verdict title (`Accepted`, `Wrong answer`, `Invalid manifest`, `Time limit exceeded`, `Error`), tests list
  with status and, for the failed one, `metric want got`; `output` below. Submissions tab from `queries.submissions`;
  Solution tab unlocks after an accepted submission (`queries.solution`); provided files shown read-only in the
  description; hints button opens the next hint (`hints_opened` / count, XP cost noted as in the lab view).
  Drafts per file in localStorage under the code view's key pattern with the file name.

- [ ] **Step 1: Failing tests** (`renderRoute` on the demo challenge path): Run shows `pod.yaml` valid; Submit with MSW returning `wrong_answer` shows the failed test name and `ready.value == 3 got 2`; `invalid_manifest` shows the guard text; accepted unlocks Solution and adds a submission row; opening a hint shows its text and `1 of 2 hints`; provided file rendered read-only.
- [ ] **Step 2:** `cd web && pnpm vitest run src/features/challenge` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `pnpm vitest run && pnpm lint && pnpm typecheck` (or `make web-check`) → PASS.
- [ ] **Step 5:** Commit `feat(web): manifest challenges run and submit on the API`.

### Task 8: e2e and the fake OpsForge

**Files:**
- Modify: `academy/internal/opsforgeapi/opsforgefake/*.go` only if `Action`/`Probe` cannot express the e2e script (they can: `Fake.Action`, `Fake.Probe`)
- Modify: `academy/cmd/opsforge-fake/main.go` (answer `dry-*`/`apply`/`ready` steps: exit 0, `ready.ok = 1`, probes passed, unless a file contains `FAIL` → `apply.exit 1` with output `error: FAIL in manifest`)
- Test: `web/e2e/challenge-manifest.spec.ts`

- [ ] **Step 1: Failing e2e**: open the demo `first-pod`, Run → "valid"; insert `FAIL`, Submit → "Invalid manifest" and the error text; restore the solution, Submit → "Accepted", Solution tab opens.
- [ ] **Step 2:** `make e2e` → FAIL.
- [ ] **Step 3:** Fake behaviour as above.
- [ ] **Step 4:** `make e2e` → PASS; `make check` → PASS.
- [ ] **Step 5:** Commit `feat(e2e): manifest challenge flow`.

### Task 9: Real lab: every pack's manifest challenge, docs

Needs the lab up (user: `sudo systemctl start incus`, `./opsforge up` or the lab already provisioned, `./opsforge api
serve` with the token copied as `ACADEMY_OPSFORGE_TOKEN_FILE`).

**Files:**
- Modify: `academy/internal/challenge/content_test.go` (`TestThePacksManifestChallenges`)
- Modify: `docs/content-model.md` (Challenge: `setup`, `provided/`, guard, cap, verdicts, hints), `CLAUDE.md` (a convention line for manifest challenges), `CHANGELOG.md` (entry with measurements: seconds per Run and Submit, sandbox count after = 0)

- [ ] **Step 1: Test** `TestThePacksManifestChallenges` (skips without `ACADEMY_OPSFORGE_URL`): for every manifest challenge in `../../../labs` and `../../testdata/packs`, through a real `opsforgeapi` client and the Service with a memory Repo: solution → `accepted`; starter → not `accepted`; then `GET /v1/sandboxes` lists none of ours. Also a guard-escape check: a privileged pod submitted as a learner file → refused by Pod Security (verdict `invalid_manifest`, apply output mentions `violates PodSecurity`).
- [ ] **Step 2:** Run with the real API: `ACADEMY_OPSFORGE_URL=http://127.0.0.1:8091 ACADEMY_OPSFORGE_TOKEN_FILE=<copy> go test ./internal/challenge/ -run ThePacksManifest -v` → PASS; fix `ReadySteps`' command against live output if needed (rerun Task 3's tests).
- [ ] **Step 3:** Docs updated; `make check` → PASS.
- [ ] **Step 4:** Commit `feat(challenge): manifest challenges verified on the live lab`.
