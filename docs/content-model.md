# Content model, database and API

Rules carried over from Phase 10: **pack files are the source of truth**, the database mirrors them and holds learner
state, importing the same content twice changes nothing, edited content flags progress made on the old revision
("updated since you completed it"), removed content is retired, never deleted.

## Flow

```
labs/<pack>/  ──(author edits)──▶  academy compile          ──▶  bundle (JSON, format 1)    ──▶  academy import
   YAML + Markdown                  Python: schema + cross-ref       validated against              Go: idempotent upsert,
                                     checks, content hashes          bundle.schema.json             retire, report
```

`academy serve` imports at start (as `opsforge serve` did) and on `POST /api/v1/admin/import` (dev).

## Pack layout

```
labs/<pack>/
  pack.yml                      # id, title, version, hint_penalty (unchanged)
  courses/<course>/
    course.yml                  # metadata + ordered sections and items
    lectures/<id>.md            # Markdown with YAML front matter
    quizzes/<id>.yml
    challenges/<id>/
      challenge.yml             # statement, difficulty, tests, limits
      starter/                  # files copied into the learner's workspace
      solution/                 # reference files, open to the learner at any time
  labs/<lab>.yml                # Phase 10 format + additions below; reusable across courses
  labs/<lab>/files/             # optional: files copied into the lab workspace (manifests to edit)
  assets/                       # images and SVG diagrams for lectures (served read-only)
  badges.yml
```

Phase 10's `curricula/` folder became two courses in M2 (`core`'s *Cloud networking basics* and *Kubernetes
Fundamentals*) and left the format: the compiler refuses a pack that still has one.

## course.yml

```yaml
title: Kubernetes Fundamentals
subtitle: Run, expose and debug workloads on a cluster spread over three regions.
level: beginner                 # beginner | intermediate | advanced
requires: []                    # course ids recommended first (shown, not enforced)
layout: stretched               # optional; sections and labs may narrow it
needs: [k3s]                    # must include what its labs and challenges need (checked by compile)
outcomes: [Read the cluster's state with kubectl, Debug a pod that will not start]
requirements: [Basic shell use (cd, ls, a text editor). No Kubernetes experience.]
description: |
  Markdown for the course page.
badge: k8s-fundamentals         # optional: awarded on completion (badges.yml)
sections:
  - title: Kubernetes and your cluster
    items:
      - lecture: containers-to-orchestration
      - quiz: architecture-check
      - lab: meet-your-cluster          # pack-level lab id
      - challenge: first-pod
```

Item ids are unique within a course; a lab id may appear in several courses. Durations come from each item
(`minutes`), summed per section and course.

## Lecture (`lectures/<id>.md`)

```markdown
---
title: Pod lifecycle
minutes: 10
resources:
  - { title: "Kubernetes docs: Pod lifecycle", url: "https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/" }
---
A pod moves through **phases** ...

![The phases of a pod](../../../assets/pod-phases.svg)

> [!NOTE]
> Restarts happen inside the pod: the pod stays, its containers restart.
```

GitHub-flavoured Markdown, GitHub-style alerts (`[!NOTE]`, `[!WARNING]`, `[!TIP]`), fenced code (` ```bash ` blocks
get Run/Paste/Copy), ` ```mermaid ` diagrams, images confined to the pack's `assets/`. No raw HTML.

## Quiz (`quizzes/<id>.yml`)

```yaml
title: Pods check
minutes: 5
pass: 70                         # percent (default 70)
xp: 20                           # first pass (default 20)
shuffle: true                    # questions and choices (default true)
time_limit: 20m                  # optional (final exams)
draw: 25                         # optional: questions drawn per attempt (final exams)
questions:
  - id: crashloop
    type: single                 # single | multiple
    prompt: |
      A pod's container exits with code 1 every few seconds. What does `kubectl get pods` show after a few restarts?
    choices: [Running, Pending, CrashLoopBackOff, ImagePullBackOff]
    answer: 2                    # index, or a list for `multiple` (all-or-nothing)
    explain: The kubelet restarts the container with a growing delay and reports the wait as CrashLoopBackOff.
    see: pod-lifecycle           # optional lecture id in the same course
```

## Challenge (`challenges/<id>/challenge.yml`)

```yaml
title: Zero-downtime rollout
difficulty: medium               # easy | medium | hard
minutes: 25
xp: 150
needs: [k3s]
statement: |
  Markdown: what to build, constraints, an example of the expected `kubectl get` output.
files: [web.yaml]                # starter/ files opened in the editor, in this order (solution/ has each)
time_limit: 120s                 # pods must be Ready within this after apply (at most 300 s)
setup:                           # optional: steps run in the sandbox before the learner's files (probe rules:
  - run: { cmd: "opsforge kubectl apply -f db.yaml" }   # no faults); provided/ files are in its workspace
tests:                           # one entry = one "test case" on the Result tab
  - name: 3 replicas ready
    probe:
      steps: [{ run: { cmd: "opsforge kubectl -n ${ns} get deploy web -o jsonpath='{.status.readyReplicas}'" }, name: ready }]
      expect: { ready.value: "== 3" }
  - name: never fewer than 3 ready during a rollout
    action:                      # optional: done by the grader before the probe
      - run: { cmd: "opsforge kubectl -n ${ns} set env deploy/web ROLL=1" }
    probe:
      steps: [{ wait_until: { cmd: "...", timeout: 90s }, name: rollout }]
      expect: { rollout.ok: "== 1" }
hints: [ ... ]                   # same hint/XP rules as labs
```

`provided/` (optional) holds files the challenge brings: applied by its `setup`, shown read-only beside the learner's
(never a name in `files`). Judging is deterministic, in `internal/challenge` (`manifest.go`):

- **Guard** (before any sandbox; 422 `/problems/invalid-manifest`): only the challenge's `files`, each at most
  64 KiB of YAML; namespaced kinds only (`allowedKinds`: workloads, Services, ConfigMaps, Secrets, PVCs, Roles,
  RoleBindings, NetworkPolicies, ...), no `metadata.namespace`, Services `ClusterIP` only, no Ingress, RoleBindings to
  a Role only and no subject namespace, Roles never on `namespaces` or `*` nor with `escalate`/`bind`/`impersonate`,
  no Service `externalIPs`/`loadBalancerIP`, no YAML merge keys (kubectl reads them differently), no top-level
  `items` (kubectl would apply them as a list), `academy-cap` as no value at all, nothing clashing with a provided
  object. The guard gives clear messages; the boundary is the learner's identity below.
- **Sandbox** per Run or Submit: `requires.needs` (default `[k3s]`), `namespace: auto`, the learner's files plus
  `provided/`, setup = the cap (Pod Security `baseline` on the namespace; a LimitRange and a ResourceQuota
  `academy-cap` bounding memory, CPU and ephemeral storage; a ServiceAccount `academy-cap` bound to the namespace's
  `admin`) then the challenge's `setup`; deleted on every path. The learner's files are dry-run and applied **as that
  account** (`kubectl --as`): the API server refuses cluster-scoped objects, namespace changes and the cap's
  removal, and RBAC escalation prevention bounds any Role they write. One run or submission per learner at a time.
- **Run**: `kubectl apply --dry-run=server -f <file>` per file (steps `dry-<i>`); each file's `ok` and kubectl's words.
- **Submit**: `apply` every file, then wait until the namespace's Deployments, StatefulSets, DaemonSets and Pods are
  ready (a bare pod that succeeded counts) within `time_limit` (`ready`); not ready = the pods and the last events (`diagnose`) and
  `time_limit_exceeded`; else each test's `action` then its `probe`, stopping at the first failure (later tests
  `not_run`; a failed test shows its expectations, never its steps).
- Verdicts: `accepted`, `wrong_answer` (a test failed), `invalid_manifest` (refused by the guard, the API server or
  Pod Security), `time_limit_exceeded`, `error` (OpsForge failure or refusal, not recorded). Seconds = apply + ready.
- Hints (both kinds): `POST .../hints` opens the next one; the first accepted submission earns
  `round-half-even(xp * max(0.5, 1 - hint_penalty * hints opened))` (the labs' rule; the pack's `hint_penalty`).
- Grader actions and probes follow the lab rule: they may change only the challenge namespace.

### Coding challenges (`kind: code`)

LeetCode's kind: the learner writes one function in Python, JavaScript or Go; the judge calls it on each case.

```yaml
kind: code
title: Two Sum
difficulty: easy
minutes: 15
xp: 50                           # default 50; the first accepted submission earns it
statement: |
  Markdown, with the examples.
function: twoSum                 # camelCase: two_sum in Python, twoSum in JavaScript, TwoSum in Go
params: [nums, target]
compare: unordered               # exact (default) | unordered: a list answer in any order
samples: 2                       # the first cases: shown, and what Run tries (default 1)
time_limit: 10s                  # default 10 s, at most 60 s (OpsForge's program step)
cases:                           # args: one per parameter; want: the answer (JSON values)
  - { args: [[2, 7, 11, 15], 9], want: [0, 1] }
hints: [ ... ]
```

`starter/` and `solution/` hold `solution.py`, `solution.js` and/or `solution.go` (the same languages in both; the
languages offered are those). The compiler emits `kind`, `function`, `params`, `compare`, `samples`, `cases`,
`languages`, `needs: [k3s]` and `tests: []`; the API's item view gives the examples (sample cases) and the number of
cases, never the others. Judging (`internal/challenge`): a sandbox per Run or Submit (`requires.runtimes`, namespace,
the learner's file + the language's judge from `harness/` + `tests.json` with the cases' arguments only), one action
with OpsForge's `program` step, the sandbox deleted; Academy compares each returned value with the case's answer
(numbers by value). Verdicts `accepted`, `wrong_answer`, `runtime_error`, `compile_error`, `time_limit_exceeded`,
`memory_limit_exceeded`, `error` (OpsForge could not judge: not recorded). A submission shows only its first failing
case. Submissions are in `challenge_submissions`; accepted ones complete the item (`challenge.accepted`).

## Labs

Phase 10's format, plus the keys below. A lab attempt runs in one OpsForge **sandbox** (architecture.md "The
OpsForge API"): Academy sends the lab's requirements (its section's `layout`/`needs`, `cluster_changes`, faults in
setup), `files`, `setup` and `teardown`; OpsForge creates it, and deleting it always runs the teardown.

| Key | Meaning |
|---|---|
| `namespace: auto` | the lab uses its sandbox's namespace (created on every cluster, deleted with the sandbox); `${ns}` in texts and commands |
| `files: [web.yaml, ...]` | copied from `labs/<lab>/files/` into the sandbox's workspace when it is created |
| step `open: web.yaml` | the step opens this file in the Editor tab |
| step `solution: [steps]` | what a learner would do to pass the step, in OpsForge's step language (faults refused): never shown (no view has the field); `TestThePacksLabs` replays every lab whose steps all have one (quiz steps need none) on the live lab, and a probe step must fail before its solution and pass after it. New labs carry solutions; a lab with one changes its hash like any edit |
| `cluster_changes: [...]` | anything outside the namespace (a node taint), shown before starting; teardown must undo it |
| `reset: setup \| snapshot` | Reset lab: teardown + setup (default), or restore snapshot `academy-baseline` (labs that break the cluster) |

## Compiled bundle

One JSON document (`academy/api/bundle.schema.json`), produced by the compiler (`internal/compiler`, `academy compile --json`;
scenario steps checked by `opsforge api validate-steps`):

```
{ contract: 1, compiled_at, packs: [{ id, title, version, hint_penalty, content_hash,
    courses: [{ id, ..., sections: [{ title, layout, needs, items: [{ id, type, ref, title, minutes, content_hash }] }] }],
    lectures: [{ course, id, title, minutes, markdown, resources, content_hash }],
    quizzes: [{ course, id, ..., questions (with answers), content_hash }],
    challenges: [{ course, id, ..., statement, starter: {path: text}, solution: {path: text}, tests, content_hash }],
    labs: [{ id, ..., body, files: {path: text}, content_hash }],
    badges: [...], assets: [{ path, sha256, bytes }] }],
  errors: [] }
```

Assets are referenced, not inlined: `academy` serves them from the pack folder after checking the hash.

## Database (Go service, goose migrations, sqlc)

Each module owns its tables (architecture.md); PostgreSQL, one baseline migration (`academy/migrations/
00001_baseline.sql`, split step 8). Types: entries are keyed by text (`<course>/<item>` for items), rows by identity
ids; documents are `jsonb`, times `timestamptz`, flags `boolean`. The attempts' `sandbox` is the OpsForge sandbox
(Go: `Attempt.Workspace`, the API's `workspace`).

```
identity     users(id, name, created_at)  sessions(id, user_id, csrf, created_at, expires_at)

catalog      content(kind, key, pack_id, course_id, position, title, content_hash, doc, retired, updated_at)
               -- one row per entry: pack, course, item, lecture, quiz, challenge, lab, badge; PK (kind, key);
               -- doc = the entry's bundle document; keys: ids, "<course>/<id>" for items, lectures, quizzes,
               -- challenges; other tables refer to an entry by (kind, key)

history      events(id, user_id, kind, subject, data, at)                   -- append-only history

progress     item_progress(user_id, course_id, item_id, content_hash, completed_at, last_opened_at)
             course_completions(user_id, course_id, completed_at)           -- the first completion
             notes(user_id, course_id, item_id, body, updated_at)           -- one note per item

quiz         quiz_attempts(id, user_id, course_id, item_id, content_hash, started_at, deadline, questions,
                           pass, offered, submitted_at, answers, correct, score, passed, xp)
                           -- questions = the drawn questions with keys (an edit never changes a running attempt)

labsession   attempts(id, user_id, lab_id, course_id, item_id, content_hash, sandbox, status,
                      started_at, finished_at, hints_used, seconds, xp, error)
                      -- status setup|running|passed|abandoned|failed; one setup/running per user (partial unique)
             step_results(id, attempt_id, step_id, passed, detail, at)      -- since the last reset
             hints_shown(attempt_id, step_id, idx, at)

workspace    file versions the editor saved against (base_sha256); the files live in the sandbox on OpsForge
             -- attempts.namespace/workspace become attempts.sandbox in the PostgreSQL baseline (split steps 7, 8)

challenge    submissions(id, user_id, item_id, content_hash, kind (run|submit), files, verdict, results,
                         runtime_ms, created_at)

rewards      user_badges(user_id, badge_id, awarded_at)                     -- rules read history's events

operations   operations(id, user_id, kind, subject, status, result, error, created_at, finished_at)
                      -- status running|done|failed (failed = could not finish; a failed setup is a done result)
```

- **Import** (`contentimport`): the bundle is flattened into entries and compared with the catalogue (`Diff`):
  only added, changed (document, position, parent) or returning entries are written, missing ones retired, in one
  transaction. One table instead of one per kind keeps that comparison generic.
- **Completion**: lectures by `item_progress`; quizzes by a passed `quiz_attempts` row; labs by a passed `attempts`
  row for that lab (a lab passed in one course completes it in every course); challenges by an `accepted`
  submission. Stale when the completion's `content_hash` differs from the item's current one.
- **Legacy import** (`academy migrate-legacy .opsforge/labs.db`): Phase 10's attempts, step results, events, badges
  and awards; hints become `hints_shown` rows from `hint.shown` events.

## Rewards

- XP: labs and challenges give `xp` less hints (at least half), quizzes `xp` on first pass, lectures nothing; best
  result per item counts.
- Badge rule types (registry `rewards.Rules`, each a small strategy type with its own tests): `labs_passed` (`min`,
  optional `course`: only its labs, `max_hints`, `max_seconds`), `lab_passed`, `course_complete` (`course`), `xp`
  (Phase 10's, with M2's courses in place of curricula). A course's `badge` is awarded when the course is completed,
  whatever the badge's rule. Later: `quiz_score` (quiz, min %), `quizzes_perfect` (min count), `challenges_accepted`
  (min, difficulty), `streak_days` (min); each also needs its entry in `compiler.ruleTypes` (the compiler validates).
- Every badge is evaluated against the whole history after each import and after each event that may earn one
  (retroactive awards, as in Phase 10). XP is not stored: best pass per lab + best attempt per quiz.

## API resources (`/api/v1`, OpenAPI 3.1 in `academy/api/openapi.yaml`)

| Method and path | Purpose |
|---|---|
| `POST /sessions` · `GET /me` | sign the local user in (cookie); user, CSRF token, XP, badge counts, running lab, resume item |
| `GET /courses` · `GET /courses/{course}` | catalogue; course page with sections, items, statuses, requirement check against the lab |
| `GET /courses/{course}/items/{item}` | the item (lecture Markdown; quiz: pass mark, limit, question count, the questions come with an attempt; lab view without probes; challenge without solution, setup or test probes, with its provided files and the hints the learner opened; hint counts, not texts) |
| `GET /progress` · `GET /courses/{course}/progress` | statuses (stale), completion, resume item |
| `POST /courses/{course}/items/{item}/complete` · `POST .../visit` | complete a lecture; record the item opened (resume point) |
| `GET/PUT /courses/{course}/items/{item}/notes` | notes |
| `POST/GET /courses/{course}/items/{item}/quiz-attempts` · `GET /quiz-attempts/{id}` · `POST /quiz-attempts/{id}/submit` | start (draw, deadline), list, read and submit a quiz; per-question results |
| `POST /labs/{lab}/attempts` (202) · `GET /attempts/current` · `GET /attempts/{id}` · `POST /attempts/{id}/checks` (202) · `POST /attempts/{id}/hints` · `POST /attempts/{id}/reset` (202) · `POST /attempts/{id}/abandon` (202) | lab session |
| `POST /courses/{course}/items/{item}/runs` (202) · `POST .../submissions` (202) · `GET .../submissions` · `GET .../solution` · `POST .../hints` | challenge (code: `{language, code}`; manifests: `{files}`) |
| `GET /workspaces/{ws}/tree` · `GET/PUT/DELETE /workspaces/{ws}/files?path=` · `POST /workspaces/{ws}/moves` | editor files (PUT with `base_sha256`: 409 when the terminal changed the file) |
| `POST /terminals` (`workspace`: start in it) → `{session}` · `WS /ws/terminal/{session}` | terminal sessions |
| `GET /schemas/kubernetes/{version}/{kind}.json` | JSON Schemas for monaco-yaml |
| `GET /lab/state` · `GET /events` (SSE) | lab map; live events |
| `GET /operations/{id}` | long operation status and result |
| `GET /badges` | XP and badges: every live badge with when it was awarded, plus retired ones already awarded |
| `POST /admin/import` | re-import packs (dev) |
