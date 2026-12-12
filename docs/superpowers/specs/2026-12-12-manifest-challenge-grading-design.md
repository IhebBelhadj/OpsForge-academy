# Grading Kubernetes (manifest) challenges

Date: 2026-12-12. Status: draft, for approval.

## Intent

The learner wants to learn Kubernetes on OpsForge Academy. Course 1 (*Kubernetes Fundamentals*) is to be finished
next, and its syllabus (`docs/kubernetes-syllabus.md`) gives every section a LeetCode-style challenge: write
manifests in the editor, **Run** checks them, **Submit** applies them and tests them on the live cluster. The format
exists (content-model.md "Challenge", `manifestChallenge` in `course.schema.json`, compiled into the bundle, one demo
challenge `first-pod`), but nothing judges it: the web view answers from mock data. This project makes manifest
challenges graded for real, so the course's challenges can be written and verified.

Grading is **deterministic**: OpsForge applies the files and the challenge's probes decide. (An LLM grader through
the tutor agent was considered and rejected: it cannot see the cluster without being given kubectl, a submitted
manifest could talk it into a verdict, and the same answer could get two verdicts while XP depends on it. A tutor
tool that *explains* a failed submission is a possible follow-up, not part of this.)

## Goals

- Run and Submit work for manifest challenges, end to end (API, operation, web view), on a throwaway sandbox each.
- The learner sees why: `kubectl`'s own error for a bad manifest, the failing test's name and what it measured for a
  wrong answer, the pods and events when nothing became ready.
- Submissions are recorded; the first accepted one earns the XP once and completes the item, exactly as code
  challenges do (progress, rewards, badges).
- A real-API test submits every pack's manifest challenge solution (must be accepted) and starter (must not be),
  as `TestThePacksCodingChallenges` does for code.

## Non-goals

- Course 1's content (lectures, quizzes, labs, its five challenges): the next project, built on this one.
- Later courses' challenge needs (decided: **Course 1's five challenges only**; the format stays open to additions):
  opting out of the readiness gate (*Honest probes*), Kustomize (`apply -k`, *Overlay per region*), metrics-server
  (*Autoscale me*), a `restricted` namespace (*Restricted-ready*), Ingress through the shared controller (*Two paths,
  one Ingress*), and challenges that change the cluster outside their namespace (*Survive a drain*).
- The tutor's "explain my submission" tool.
- Client-side schema validation in the editor (the content model mentions it; later).

## Anti-goals

- A learner's files must never reach outside the sandbox's namespace (another namespace, cluster-scoped objects,
  the lab's own workloads). Grading must never weaken that.
- The hidden parts stay hidden: probe commands, test actions and the solution never reach the browser before
  acceptance (the solution) or at all (probes, actions).
- No grading path that depends on an OpsForge checkout (workspace rule): everything goes through the HTTP contract.

## Constraints

- Workspace rule: a change Academy needs from the lab is a contract change in `opsforge/` first (tests, golden, a
  minor, committed), then `make contract-update` here.
- Academy's own rules (CLAUDE.md): contract-first (`openapi.yaml`, `make gen`, tests, handlers), generated files
  committed, depguard layering, one new goose migration for schema changes, httpapi's contract-test coverage rule.
- Lab RAM budget: a challenge adds at most ~300 MiB of requests; several challenge sandboxes may coexist (no faults,
  no cluster changes), so each must be capped.
- The live lab (Incus) is currently stopped; unit and fake-OpsForge tests carry most of the work, the real-API
  tests run once the user starts it (`sudo systemctl start incus`, then the lab and `./opsforge api serve`).

## Approaches considered

- **A. A manifest kind inside `internal/challenge` (chosen).** Same sandbox per Run/Submit, same operations, same
  submissions table, XP, completion and API routes; only the judging differs by kind. Least new code; code and
  manifest challenges stay one feature for progress and rewards.
- **B. A separate `manifestchallenge` module.** Cleaner boundary, but duplicates submissions, XP, completion sources
  and the API plumbing that A reuses.
- **C. Grade in the learner's lab sandbox.** Rejected: leftovers of their experiments would leak into the verdict.
- **(LLM grading through the tutor.)** Rejected by the user in favour of deterministic grading (see Intent).

The user picked A.

## Design

### 1. OpsForge: named `run` steps' output (contract minor 3, OpsForge 1.3.0)

Today only `program` steps return their output (`runOutput.outputs`); a `run` step keeps only stdout, for its
`value` metric (`ScenarioRun.shell` returns `res.stdout`), and drops it. Change: a **named** `run` step's stdout and
stderr, merged in order (last 64 KiB, like programs), also go to `outputs[name]` (kubectl's errors are on stderr);
`value` keeps reading stdout only. This goes in `run` and in sandbox `actions` (probes are unchanged: `probeOutput` has no
`outputs`). Additive: `CONTRACT_MINOR = 3`, a row in `contract/README.md`'s table, the schema's `outputs`
description updated, a pytest case and the golden `run.golden.json` (`x`'s output appears), `VERSION` 1.3.0,
CHANGELOG. Committed in `opsforge/`, then `make contract-update OPSFORGE_REPO=../opsforge OPSFORGE_REF=<commit or
v1.3.0>` here, and `opsforgeapi.MinMinor`/`MinRelease` raised to 3 / 1.3.0 because Academy starts relying on it.

Authors' existing named `run` steps (labs) now produce outputs Academy ignores; nothing else changes for them.

### 2. Academy domain: the manifest judge (`internal/challenge`)

`Decode` stops refusing manifest challenges: the entry decodes into a definition with a kind (`code` | `manifest`).
For a manifest challenge it holds `files`, `starter`, `solution`, `needs`, `time_limit_s`, `xp` and `tests` (name,
action steps, probe). Suggested shape: `Def` keeps the code fields and gains `Files`, `Needs`, `Tests`; `Kind`
decides. (Exact Go shape is the builder's.)

**Guard (pure, before any sandbox).** The submitted files are parsed as YAML streams in Academy. Each must be within
the challenge's `files` (no other names), ≤ 64 KiB each, and every document must:
- have `apiVersion`, `kind`, `metadata.name`;
- be of an **allowed kind**: `Pod, Deployment, ReplicaSet, StatefulSet, DaemonSet, Job, CronJob, Service,
  ConfigMap, Secret, PersistentVolumeClaim, ServiceAccount, Role, RoleBinding, NetworkPolicy, Ingress,
  PodDisruptionBudget, HorizontalPodAutoscaler, LimitRange, ResourceQuota` (all namespaced);
- have **no `metadata.namespace`** (the learner cannot know the sandbox's; the files land in it by default), refused
  with a clear message;
- for `RoleBinding`, reference only a `Role` (not a `ClusterRole`) and subjects in the same namespace.
A file failing the guard is `invalid_manifest` with the guard's message, without creating a sandbox. (kubectl's
`-n` mismatch check is a second line, not the only one.)

**Run** (nothing recorded): sandbox, then one action: per file a named step
`dry-<i>: run: opsforge kubectl apply --dry-run=server -f <file>`. Verdict `accepted` (shown as "valid") when every
step exits 0, else `invalid_manifest`; the result lists each file with kubectl's output (from `outputs`).

**Submit** (recorded), in one sandbox, stopping at the first failure:
1. **apply**: action `apply: run: opsforge kubectl apply -f <file1> -f <file2> ...` (the challenge's `files` order).
   Exit ≠ 0 → `invalid_manifest`, kubectl's output shown.
2. **ready**: action with a `wait_until` (timeout = `time_limit_s`) until every Deployment/StatefulSet/DaemonSet in
   the namespace is rolled out and every pod not owned by a Job is Ready (one shell command; the builder writes and
   tests it). Not ready in time → `time_limit_exceeded`, with a diagnostic action's output: `kubectl get
   pods -o wide` and the namespace's last events (named step `diagnose`).
3. **tests**, in order: the test's `action` (if any) through `Act`, then its `probe` through `Probe`. A failed probe
   → `wrong_answer`; the result shows the test's name and its expectations (`metric`, `want`, `got`), never the
   probe's commands. The others' names are shown as passed / not run.
4. Accepted when every test passes. `error` (OpsForge failed: refused, lost job, busy) is not recorded, as for code.

Verdicts: `accepted`, `wrong_answer`, `invalid_manifest`, `time_limit_exceeded`, `error`.

**Sandbox request**: `kind: challenge`, `requires.needs` = the challenge's needs (default `[k3s]`), `namespace:
true`, `files` = the submitted files, `expires_after` = `SandboxExpiry`, and a **setup** applying a ResourceQuota
`academy-cap` with count limits only (`pods: 12`, `services: 10`, `persistentvolumeclaims: 4`, ...) so a learner's
`replicas: 500` is refused without forcing requests on their pods. The guard keeps learners from deleting it (they
can submit a ResourceQuota, but only their own names; the builder checks a learner object named `academy-cap` is
refused).

**Provided objects (`setup`).** Course 1's *Find me by name* tests a Service against a *provided* Deployment. A
manifest challenge gets an optional `setup` (scenario steps, as a lab's: typically `opsforge kubectl apply -f`
of a file under `challenges/<id>/provided/`, copied into the sandbox's workspace with the learner's files and
included in the content hash). It runs after the cap below, before the learner's apply. The statement shows
provided files read-only (the view gets `provided`: name → content). The guard refuses a learner object with the
same kind and name as a provided one, and the readiness gate counts provided workloads too.

**Containment (namespace, Pod Security, network exposure, memory).** Besides the guard above:
- The sandbox's setup labels its namespace `pod-security.kubernetes.io/enforce=baseline` (no privileged pods,
  `hostPath`, `hostNetwork`/`hostPID`/`hostIPC`, `hostPort`, added capabilities), so a learner cannot reach the node.
- The guard refuses `Service` types other than `ClusterIP` (and headless), and `Ingress` (later courses).
- A **LimitRange** `academy-cap` gives every container default limits (memory 128 Mi, CPU 250m) and requests (32
  Mi, 25m) and a max of 256 Mi, and a **ResourceQuota** `academy-cap` caps the namespace at `pods: 8`,
  `limits.memory: 512Mi`, `requests.memory: 256Mi`, `services: 6`, `persistentvolumeclaims: 2`. Pods without limits
  get the defaults, so the quota never forces learners to write them. Learner objects named `academy-cap` are
  refused; learner LimitRange/ResourceQuota objects are allowed (later courses) and can only tighten.

**Hints.** Challenge hints follow the lab rule (content-model.md: "same hint/XP rules as labs"): `POST
/courses/{c}/items/{i}/hints/{n}` opens hint n (in order) and returns its text; opened hints are stored per user and
item (migration 00003, a `challenge_hints` table), and the first accepted submission's XP is reduced by the pack's
`hint_penalty` per opened hint (at least half, as `labsession.PassXP`). Applies to code challenges as well.

### 3. Storage

Migration `00003`: `challenge_hints` (above), and `challenge_submissions.files jsonb NULL` (the submitted files, name → content); manifest rows have
`language = 'yaml'` and `code = ''`. sqlc regenerated; `Submission` gains `Files`.

### 4. API (`academy/api/openapi.yaml`, contract-first)

- The `runs` and `submissions` POST bodies accept either `CodeRequest` (`language`, `code`) or a new
  `ManifestRequest` (`files`: name → content). The handler dispatches on the item's kind; the wrong shape for the
  item is 422 (a problem the builder names, e.g. `/problems/wrong-request`).
- `Verdict` gains `invalid_manifest`.
- `ChallengeOutcome`: `language` becomes optional (absent for manifests); new optional `files` (per file: name, ok,
  output: the Run's dry-run lines, or apply's output) and `tests` (per test: name, `status` passed | failed | not
  run, `expectations` for the failed one); `cases` stays `[]` for manifests.
- `Submission`: `code` optional, new optional `files`, `language` allows `yaml` (a separate enum from
  `CodeLanguage`, which requests keep).
- `Solution.files` for a manifest challenge: the solution's files by name (already the shape).
- Contract tests for every new response, per httpapi's TestMain rule.

### 5. Web (`features/challenge/challenge-view.tsx`)

`ManifestChallengeView` drops the mock: Run/Submit call `actions.runChallenge`/`submitChallenge` (or the existing
code actions widened) with `files`, follow `awaitOperation`, and render the outcome (per-file output for Run;
verdict, tests and output for Submit). Submissions and the solution come from the existing queries (the solution
tab unlocks after an accepted submission). Drafts per file in localStorage, as the code view does. MSW fixtures and
page tests for accepted, invalid manifest, wrong answer and time limit; the e2e suite's fake OpsForge answers
`Fake.Action` for manifest steps.

### 6. Compiler

- Manifest challenges must have a non-empty `solution/` covering the same file names as `files`.
- A test's `action` and `probe` keep being checked by `validate-steps` (already).
- Refuse `cluster_changes`-style needs for now (nothing to do if the schema has no such key: confirm).
- `time_limit` at most 300 s for manifests (a sandbox should not sit for longer).

### 7. Tests

- Domain: the guard (every refusal, multi-document files, an empty document), the step builders, verdict mapping
  from fake `RunResult`/`ProbeResult`.
- Service: with fake Sandboxes (as `service_test.go` does): each verdict, sandbox deleted on every path, XP once.
- httpapi: contract tests for both request shapes and every new response.
- Real API (`TestReal*`, skipped without `ACADEMY_OPSFORGE_URL`): `TestThePacksManifestChallenges` submits every
  pack's manifest challenge solution (accepted) and starter (not accepted). This is how Course 1's challenges get
  verified in the next project.
- OpsForge: pytest for the named `run` output, golden updated.

## Left to the builder

- Go shapes of `Def`/`Result` for the two kinds, and whether `Result` grows or a manifest result type is added.
- The readiness command and the diagnose command (tested live once the lab is up).
- Problem type names and the exact quota numbers (within the RAM budget).
- Whether the web actions are widened or new ones are added.

## Calls made by Claude (to review)

- The namespace rule: learners write **no** `metadata.namespace`.
- The allowed-kinds list; `ClusterIP` Services only; no Ingress yet.
- Pod Security `baseline` on challenge namespaces; LimitRange defaults plus a memory quota (512 Mi limits per
  sandbox) instead of a count-only quota.
- Provided objects through a challenge `setup` and a `provided/` folder.
- Challenge hints in scope, with the labs' XP rule, for code challenges too.
- Scope: Course 1's challenges; later courses' needs are future format additions.
- `language = 'yaml'` with a `files` column rather than a new table.
- Contract minor 3: named `run` steps' stdout+stderr in `outputs`, in actions only (not probes).
