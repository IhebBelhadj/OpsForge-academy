# Kubernetes Fundamentals, the whole course: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Finish Course 1 (*Kubernetes Fundamentals*) to the syllabus (15 new lectures, 4 quizzes, 6 labs, 5
manifest challenges), every lab and challenge passed on the live lab, plus hidden lab solutions and a live test that
replays every lab that has them.

**Architecture:** One platform task first (a lab step's `solution`, checked by the compiler, decoded by labsession,
never shown; `TestThePacksLabs` replays solutions on the real API), then one task per course section, each verified
live before the next (approach A), then the course page, docs and a full run.

**Tech Stack:** Go (compiler, labsession, live tests), content packs (Markdown, YAML), OpsForge API 1.3.0.

**Spec:** `docs/superpowers/specs/2026-12-12-kubernetes-fundamentals-course-design.md`

## Global Constraints

- Work on `master` directly (the user's decision). Never stage the user's files: `web/src/features/editor/editor-surface.tsx`,
  `web/src/features/editor/monaco-color.test.ts`, `docs/superpowers/plans/2026-12-06-opsforge-brand-just-courses.md`.
  Stage paths explicitly, never `git add -A`.
- Commits: `feat(<scope>): <message>`, no Claude co-author trailer.
- Content folder: `labs/core/` (`courses/kubernetes-fundamentals/{course.yml,lectures/,quizzes/,challenges/}`,
  `labs/<id>.yml` + `labs/<id>/files/`).
- New labs: `layout: stretched`, `needs: [k3s]`, `namespace: auto` (`${ns}`), checks only observe, faults only in
  `setup`, `teardown` deletes what setup made outside the namespace (nothing, ideally); ≤ 300 MiB requests.
- Commands in texts and steps: `opsforge kubectl ...`, never `./opsforge`.
- Images: `traefik/whoami:v1.11.0` (servers), `busybox:1.37.0` (clients, scripts, logs). Pinned tags only.
- Challenges fit the cap: ≤ 8 pods, ≤ 256Mi and ≤ 500m per container, quota limits.memory 512Mi (default limit
  128Mi per container: 4 containers fill it).
- Lectures 250-450 words, front matter `title`, `minutes`, `resources` (official docs links), house style of the
  existing five (second person, on this cluster: a-cp1, b-w1, c-w1, regions a/b/c; `[!NOTE]` alerts).
- Existing lectures, quizzes and labs are not edited (their hashes stay).
- Live runs: `export ACADEMY_OPSFORGE_URL=http://127.0.0.1:8091 ACADEMY_OPSFORGE_TOKEN_FILE=<copy of
  ../opsforge/.opsforge/api-token, mode 600>` (the API is `./opsforge api serve` in `../opsforge`, 1.3.0).
- Every lab and challenge text is checked against what the live run printed before its section is committed.

## Review Focus

1. A probe that passes before the learner does the step: the live test probes each probe step before running its
   solution and requires a failure (Task 1).
2. A lab that leaves the cluster changed: every section ends with `./opsforge verify` green in `../opsforge` and no
   sandbox left (`ours` empty in both live tests) (Tasks 2-7).
3. First image pulls slower than the probe's timeout: `wait_until` timeouts ≥ 120s wherever a new image is pulled;
   the live run's durations are recorded in the CHANGELOG (Tasks 2-8).
4. A quiz key that depends on the lab's state of the day (which node runs CoreDNS): no quiz asks it; Meet your
   cluster compares the learner's answer with live `kubectl` output (Task 2).
5. A challenge starter that is accepted (a too-weak test, e.g. the zero-downtime sampler missing the dip): the live
   challenge test requires every starter not accepted (existing, Tasks 3-7).

---

### Task 1: Hidden lab solutions and the live lab test

**Files:**
- Modify: `academy/api/labpack.schema.json` (step `solution`), `academy/internal/compiler/validate.go` (check it),
  `academy/internal/labsession/domain.go` (`Step.Solution`, `Definition.SandboxRequest`),
  `academy/internal/labsession/service.go` (use it), `academy/internal/challenge/live_test.go` (key by pack)
- Create: `academy/internal/labsession/live_test.go`
- Modify: `academy/testdata/packs/demo/labs/meet-the-cluster.yml` (one solution), `academy/testdata/bundle.golden.json`
  (regenerated), `docs/content-model.md`, `CLAUDE.md`
- Test: `academy/internal/compiler/compiler_test.go`, `academy/internal/labsession/domain_test.go`

**Interfaces:**
- Produces: lab step key `solution:` = a list of steps in OpsForge's step language (like `setup`), checked as a
  `lab.StepSet{NoFaults: true}`; `labsession.Step.Solution []json.RawMessage`;
  `func (d Definition) SandboxRequest(user int64) lab.SandboxRequest` (replaces `Service.request`);
  `TestThePacksLabs` with one subtest per lab id that has solutions (`-run 'TestThePacksLabs/<id>'`).
  `TestThePacksManifestChallenges` subtests become `<pack>/<id>` (e.g. `core/first-pod`).

- [ ] **Step 1: Write the failing tests**
  - `compiler_test.go` `TestLabSolutionsAreChecked`: a lab step with `solution: [{run: {cmd: "true"}}]` compiles
    with no error and the set is sent to the toolchain with `faults: false`; `solution: [{fault: ...}]` (any
    fault step) is an error naming `labs/<id>/<step>: solution: `; `solution: "text"` (not a list) is an error.
  - `domain_test.go` `TestDecodeReadsSolutions`: `Decode` of a lab whose second step has a one-step solution gives
    `Steps[1].Solution` of length 1 and `Steps[0].Solution` nil; `TestSandboxRequest`: `d.SandboxRequest(7)` has
    `Kind "lab"`, `Label "lab <id> (user 7)"`, `Requires.Faults true` and the definition's setup/teardown/files.
- [ ] **Step 2: Run them**: `cd academy && go test ./internal/compiler ./internal/labsession -run 'Solution|SandboxRequest'`
  Expected: FAIL (unknown key `solution` / undefined `Solution`, `SandboxRequest`).
- [ ] **Step 3: Implement**: schema property `"solution": {"type": "array", "items": {"type": "object"}}`; in
  `validate.go`'s per-step loop `p.steps(at+"solution: ", lab.StepSet{Steps: steps, NoFaults: true})` when present;
  `Decode` reads `Solution []json.RawMessage` per step; move `Service.request` to `Definition.SandboxRequest`.
- [ ] **Step 4: Run them**: same command. Expected: PASS.
- [ ] **Step 5: The demo lab gets a solution and nothing leaks**: add `solution:` to the first step of
  `testdata/packs/demo/labs/meet-the-cluster.yml`; `ACADEMY_UPDATE_GOLDEN=1 go test ./internal/compiler`, review the
  diff (only that lab's body and hash change); `go test ./internal/catalog -run TestNoItemLeaksWhatIsEarned`
  Expected: PASS (`"solution"` is already in its secrets list; it fails if a view ever carries the field).
- [ ] **Step 6: `TestThePacksLabs` in `internal/labsession/live_test.go`** (package `labsession_test`, skip without
  `ACADEMY_OPSFORGE_*`, reuse the challenge live test's helpers by copying `liveClient` and `ours` with
  `liveUser = 4243`). Compile `../../../labs` checked; for each lab whose steps all have a solution, a subtest:
  `Create(d.SandboxRequest(liveUser))` (retry `lab.ErrBusy` up to 15 min), `Await`; for each step in order:
  probe step → `Probe` must **not** pass (log its results), `Act(solution)` (log every output), `Probe` must pass
  (log results); quiz step → nothing to run (log the answer index); confirm step → `Act(solution)` if any. Always
  `Delete` (with `context.WithoutCancel`); at the end `ours` is empty. Log the seconds per step.
- [ ] **Step 7: Run it on the demo pack's lab**: the content folder defaults to `../../../labs` and
  `ACADEMY_LIVE_CONTENT` overrides it; run `ACADEMY_LIVE_CONTENT=../../testdata/packs go test ./internal/labsession
  -run TestThePacksLabs -v -timeout 30m` Expected: `--- PASS: TestThePacksLabs/meet-the-cluster`.
- [ ] **Step 8: Challenge live test keyed by pack**: `compiled` keys `out.challenges` by `<pack>/<id>`, subtests
  named so. Run `go test ./internal/challenge -run TestThePacksManifestChallenges -v -timeout 30m` Expected: PASS
  with `demo/first-pod`, `demo/find-me`.
- [ ] **Step 9: Docs**: content-model.md (lab step table: `solution`, hidden, replayed by `TestThePacksLabs`, a
  probe must fail before it); CLAUDE.md (conventions: new labs carry solutions; run `TestThePacksLabs/<id>` after
  touching a lab). `make check` with `ACADEMY_OPSFORGE_*` Expected: passes.
- [ ] **Step 10: Commit**: `feat(lab): hidden step solutions, replayed on the live lab by TestThePacksLabs`.

### Tasks 2-7: one course section each

Every section task has the same steps; each task below lists only its items and facts.

- [ ] **A. RED:** run the section's live subtests (`go test ./internal/labsession -run 'TestThePacksLabs/<lab>' -v`,
  `go test ./internal/challenge -run 'TestThePacksManifestChallenges/core/<challenge>' -v`). Expected: no `--- PASS`
  line for them (they do not exist yet).
- [ ] **B. Lectures:** write each in `lectures/<id>.md` (250-450 words, the facts listed).
- [ ] **C. Quiz:** `quizzes/<id>.yml`, every question with `explain` and `see` (a lecture of this course).
- [ ] **D. Labs:** `labs/core/labs/<id>.yml` with a `solution` on every step; texts use `${ns}`.
- [ ] **E. Challenge:** `challenges/<id>/challenge.yml` + `starter/` + `solution/` (+ `provided/`), as the demo
  pack's `find-me` and `first-pod`; the starter must not pass.
- [ ] **F. course.yml:** the section with its items in the order listed (moving existing items is hash-free).
- [ ] **G. Compile checked:** `make academy-validate` with `ACADEMY_OPSFORGE_*`. Expected: no errors.
- [ ] **H. GREEN live:** the commands of A. Expected: `--- PASS` for each; then read every logged output and
  correct any lab or challenge text that does not match it (re-run after a correction).
- [ ] **I. Cluster clean:** in `../opsforge`, `./opsforge verify` Expected: green; no sandbox left.
- [ ] **J. Commit:** the section's paths only: `feat(course): Kubernetes Fundamentals section <n>, <title>`.

### Task 2: Section 1, Kubernetes and your cluster

- 📖 `from-containers-to-orchestration` (~6 min): what a runtime does (namespaces, cgroups, images) and leaves to
  you (placement, restarts, networking between hosts, rollouts); what an orchestrator adds; the lab's three sites.
- Existing, in order after it: `control-plane-and-nodes`, `desired-state`, quiz `architecture-check`.
- ⌨ `meet-your-cluster` (15 min, xp 100): files `answers/coredns-node.txt`, `answers/nodes.txt`,
  `answers/traefik-pods.txt` (empty in `labs/meet-your-cluster/files/`). Steps: `nodes` (count nodes, write it;
  probe: file content == `kubectl get nodes --no-headers | wc -l`), `coredns` (find CoreDNS's node; probe:
  file == `-n kube-system get pods -l k8s-app=kube-dns -o jsonpath='{.items[0].spec.nodeName}'`), `traefik` (count
  Traefik's pods; probe: file == the live count), `explore` (confirm: `cluster-info`, `api-resources`). Probes
  compare trimmed contents. A probe fails while its file is empty (Review Focus 1).
- No challenge.

### Task 3: Section 2, Talking to the API with kubectl

- 📖 `objects-spec-and-status` (apiVersion/kind/metadata/spec/status, groups and versions, `kubectl explain
  pod.spec.containers`), `imperative-and-declarative` (`run`/`create` vs `apply -f`, last-applied, why git),
  `output-formats` (`-o wide|yaml|json|jsonpath|custom-columns`, `--show-labels`, `-L`). Order: these three around
  the existing `labels-and-selectors` (objects, imperative, labels, output).
- ❓ `kubectl-check` (10 questions).
- ⌨ `first-objects` (20 min): setup creates two pods labelled `tier=old` (busybox `sleep 3600`). Steps: `run`
  (imperative `hello-cli` pod; probe Running), `manifest` (open `hello.yaml` from files, labels `app=hello,tier=web`,
  apply; probe pod `hello` Running with both labels), `select` (confirm: `get pods -l tier=web`), `clean` (delete
  by label; probe: no pod with `tier=old`).
- Existing ⌨ `nodes-and-regions` after it.
- 💻 `first-pod` (easy, files `pod.yaml`): Pod `hello`, labels `app=hello,tier=web`, container port named `http`
  80, requests cpu and memory. Tests: Running; both labels; port `http`; requests set. Image whoami.

### Task 4: Section 3, Pods

- 📖 `what-is-a-pod` (shared network namespace and volumes, one process per container, pods are disposable),
  `pod-lifecycle` (Pending/Running/Succeeded/Failed, Waiting/Running/Terminated, restartPolicy, CrashLoopBackOff
  back-off 10s doubling to 5 min), `multi-container-pods` (sidecars, init containers, native sidecars:
  `restartPolicy: Always` on an init container), `describe-and-events` (reading `describe`, `get events
  --sort-by=.lastTimestamp`, `logs --previous`).
- ❓ `pods-check` (10, one shows a `describe` excerpt with `ErrImagePull`/`Back-off restarting failed container`).
- ⌨ `debug-a-crashing-pod` (20 min): setup applies `crasher` (busybox, command exits 1) and `typo` (whoami with tag
  `v1.11.99`); files hold both manifests. Steps: `find` (quiz: which pod has a wrong image tag), `fix-command`
  (probe: `crasher` Running and its restart count unchanged over 15 s: sample twice), `fix-image` (probe: `typo`
  Running with image `traefik/whoami:v1.11.0`).
- ⌨ `init-containers` (15 min): setup applies pod `app` whose init container loops `nslookup db.${ns}.svc.cluster.local`
  until it resolves. Steps: `stuck` (quiz: what `get pod app` shows, `Init:0/1`), `service` (create Service `db`;
  probe: pod `Initialized=True` and Running within 120 s).
- 💻 `sidecar-logger` (easy, files `pod.yaml`): app busybox appends a line every second to
  `/var/log/app/app.log`, sidecar `tail -F` of it, `emptyDir`. Tests: both containers ready; `logs logger -c
  sidecar` contains the app's line text.

### Task 5: Section 4, Deployments and ReplicaSets

- Existing `deployments-and-replicasets` first; 📖 `rolling-updates` (`maxSurge`, `maxUnavailable` and their
  rounding, `rollout status/history/undo`, `--to-revision`), `recreate-or-rolling` (when Recreate, why readiness
  decides what "available" means: Course 2 continues).
- Existing ❓ `deployments-check`.
- ⌨ `roll-out-and-roll-back` (20 min): steps `v1` (deployment `web` 3 replicas whoami `v1.10.4`; probe 3 ready),
  `v2` (`set image` to `v1.11.0`; probe all ready on v1.11.0), `v3` (`set image` to `v1.11.99`; probe: the rollout
  is stuck: `rollout status --timeout=5s` fails and a pod has `ImagePullBackOff`/`ErrImagePull`), `undo` (probe:
  image `v1.11.0`, 3 ready, no pod with `v1.11.99`). Both whoami tags are pulled in the live run first.
- Existing ⌨ `scale-across-regions`.
- 💻 `zero-downtime-rollout` (medium, files `deployment.yaml`): Deployment `web`, 3 replicas, whoami, never below 3
  ready. Starter: `maxUnavailable: 1`, no readiness probe. Tests: `ready` (3 ready replicas); `readiness` (the
  template has a `readinessProbe`); `rollout` (action: `set env deploy/web ROLL=1`; probe: a run step samples
  `.status.readyReplicas` every 0.2 s until `rollout status` completes, timeout 120 s, printing the minimum;
  expect `min.value: ">= 3"`). With surge 1, 4 pods × 128Mi default fill the quota: the solution sets requests
  and limits of 32Mi/64Mi.

### Task 6: Section 5, Services and DNS

- 📖 `services-and-endpoints` (ClusterIP, EndpointSlices, kube-proxy's rules, `targetPort` by name),
  `nodeport-and-traefik` (NodePort range, why LoadBalancer stays pending here: servicelb disabled; Traefik on
  80/443 behind each gateway; Ingress is Course 3), `service-discovery` (CoreDNS, `<svc>.<ns>.svc.cluster.local`,
  the pod's `resolv.conf` search list, short names within a namespace).
- ❓ `services-check` (10).
- ⌨ `expose-and-discover` (20 min): setup applies Deployment `web` (3 whoami). Steps: `expose` (Service `web` port
  80; probe: EndpointSlice has 3 addresses), `call` (a client pod `wget -qO- web.${ns}`; probe: same call from a
  busybox pod returns `Hostname:`), `break` (patch the selector to `app=wrong`; probe: 0 endpoints), `fix` (probe:
  3 endpoints and the call works again). The `break` probe fails before the patch (3 endpoints): Review Focus 1.
- 💻 `find-me-by-name` (easy, files `service.yaml`, `provided/deployment.yaml`: Deployment `api`, whoami with
  `--port=8080` and a container port named `http`): Service `api`, port 8080 → `targetPort: http`. Tests:
  endpoints ≥ 1; http from a busybox pod to `api.${ns}:8080` contains `Hostname:`.

### Task 7: Section 6, Namespaces and the shape of a cluster; the final quiz

- 📖 `namespaces-and-contexts` (namespaced vs cluster-wide: `api-resources --namespaced`; `-n`, `-A`, contexts and
  `kubectl config set-context --current --namespace`; your lab namespace), `where-the-system-lives`
  (`kube-system`: CoreDNS, Traefik, local-path, metrics off; K3s's addons; what not to touch).
- 💻 `wrong-selector` (easy, files `deployment.yaml`, `service.yaml`, `client.yaml` as the starter, three mismatches:
  the Deployment's selector vs template labels, the Service's selector, the Service's targetPort name). Tests:
  Deployment ready; Service has endpoints; the client pod's call returns `Hostname:`.
- ❓ `fundamentals-final` (40 questions over sections 1-6, `draw: 25`, `pass: 70`, `shuffle: true`), at the end of
  section 6.
- Section 7 `When a region fails` (existing `node-heartbeats-and-eviction`, `losing-a-site`) stays last, its title
  noting Course 3 continues it.

### Task 8: The course page, docs and the full run

**Files:** `labs/core/courses/kubernetes-fundamentals/course.yml`, `docs/kubernetes-syllabus.md`, `CHANGELOG.md`,
`CLAUDE.md`.

- [ ] **Step 1:** course.yml: `outcomes` = the syllabus's (read the cluster with kubectl; write and apply manifests;
  run, update and roll back Deployments; expose them with Services; debug the common pod failures; follow a cluster
  through the loss of a region); `description` drops "This first version..." and says it opens the Kubernetes
  track (Courses 2-4 build on it).
- [ ] **Step 2:** syllabus: Course 1 marked built (date), item names as built, Losing a site's interim place.
- [ ] **Step 3: The whole course live:** `go test ./internal/labsession -run TestThePacksLabs -v -timeout 60m` and
  `go test ./internal/challenge -run TestThePacksManifestChallenges -v -timeout 60m` Expected: all PASS; `make check`
  with `ACADEMY_OPSFORGE_*` and `make e2e` Expected: pass; `./opsforge verify` green.
- [ ] **Step 4:** CHANGELOG Unreleased entry with counts and the measured seconds per lab and challenge; CLAUDE.md
  "Now" line. Commit `feat(course): Kubernetes Fundamentals complete`.
