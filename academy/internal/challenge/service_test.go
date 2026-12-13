package challenge_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IhebBelhadj/opsforge-academy/academy/internal/catalog"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/challenge"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/lab"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/operations"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/platform"
)

var t0 = time.Date(2026, 10, 29, 9, 0, 0, 0, time.UTC)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return t0 }

type memRepo struct {
	mu    sync.Mutex
	subs  []challenge.Submission
	hints map[string]map[int]bool // user/course/item -> opened hints
}

func (r *memRepo) OpenHint(_ context.Context, user int64, course, item string, n int, _ time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.hints == nil {
		r.hints = map[string]map[int]bool{}
	}
	k := fmt.Sprint(user, "/", course, "/", item)
	if r.hints[k] == nil {
		r.hints[k] = map[int]bool{}
	}
	r.hints[k][n] = true
	return nil
}

func (r *memRepo) Hints(_ context.Context, user int64, course, item string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.hints[fmt.Sprint(user, "/", course, "/", item)]), nil
}

func (r *memRepo) Create(_ context.Context, s challenge.Submission) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s.ID = int64(len(r.subs) + 1)
	r.subs = append(r.subs, s)
	return s.ID, nil
}

func (r *memRepo) Submissions(_ context.Context, user int64, course, item string) ([]challenge.Submission, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []challenge.Submission
	for i := len(r.subs) - 1; i >= 0; i-- {
		if s := r.subs[i]; s.UserID == user && s.Course == course && s.Item == item {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *memRepo) Accepted(_ context.Context, user int64) ([]challenge.Submission, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []challenge.Submission
	for _, s := range r.subs {
		if s.UserID == user && s.Verdict == challenge.Accepted {
			out = append(out, s)
		}
	}
	return out, nil
}

// content holds the course "dsa": two-sum (a coding challenge) and pods (a manifest challenge).
type content struct{}

func (content) Content(_ context.Context, course, id string) (catalog.ItemRef, catalog.Entry, error) {
	if course != "dsa" {
		return catalog.ItemRef{}, catalog.Entry{}, catalog.ErrNotFound
	}
	switch id {
	case "two-sum":
		d := twoSum()
		d.Solution = map[string]string{"solution.py": "py", "solution.js": "js", "solution.go": "go"}
		doc, _ := json.Marshal(d)
		return catalog.ItemRef{ID: id, Type: catalog.ItemChallenge, Ref: id, Hash: "H1"}, catalog.Entry{Doc: doc}, nil
	case "pods":
		d := manifestDef()
		d.Kind = "" // as the bundle holds a manifest challenge
		d.Setup = []json.RawMessage{raw(`{"run":{"cmd":"opsforge kubectl apply -f web.yaml"}}`)}
		d.Solution = map[string]string{"pod.yaml": "solution", "svc.yaml": "solution"}
		d.Hints = []string{"look at the kind", "look at the name"}
		doc, _ := json.Marshal(d)
		return catalog.ItemRef{ID: id, Type: catalog.ItemChallenge, Ref: id, Hash: "H2"},
			catalog.Entry{Doc: doc, PackID: "core"}, nil
	case "intro":
		return catalog.ItemRef{ID: id, Type: catalog.ItemLecture}, catalog.Entry{}, nil
	}
	return catalog.ItemRef{}, catalog.Entry{}, catalog.ErrNotFound
}

func (content) Entry(_ context.Context, kind catalog.Kind, key string) (catalog.Entry, error) {
	if kind == catalog.KindPack && key == "core" {
		return catalog.Entry{Kind: kind, Key: key, Doc: []byte(`{"hint_penalty":0.1}`)}, nil
	}
	return catalog.Entry{}, catalog.ErrNotFound
}

// sandboxes is OpsForge: Judge answers the action with the judge's output (from the files it got); act, when set,
// answers instead (manifest steps, by their names); probe answers the probes.
type sandboxes struct {
	mu      sync.Mutex
	refuse  error
	created []lab.SandboxRequest
	acted   [][]json.RawMessage
	probed  []lab.ProbeRequest
	deleted []string
	judge   func(files map[string]string) lab.RunResult
	act     func(names []string) (lab.RunResult, error)
	probe   func(n int) (lab.ProbeResult, error)
	await   func() // called while the sandbox is awaited, inside the operation
}

// names are the steps' names (or their kind when unnamed).
func names(steps []json.RawMessage) []string {
	var out []string
	for _, s := range steps {
		var m map[string]any
		_ = json.Unmarshal(s, &m)
		name, _ := m["name"].(string)
		if name == "" {
			for k := range m {
				name = k
			}
		}
		out = append(out, name)
	}
	return out
}

func (s *sandboxes) Probe(_ context.Context, _ string, req lab.ProbeRequest) (lab.ProbeResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.probed = append(s.probed, req)
	return s.probe(len(s.probed) - 1)
}

func (s *sandboxes) Create(_ context.Context, req lab.SandboxRequest) (lab.Pending, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refuse != nil {
		return lab.Pending{}, s.refuse
	}
	s.created = append(s.created, req)
	return lab.Pending{Sandbox: "sb1", Job: "j1"}, nil
}

func (s *sandboxes) Await(context.Context, lab.Pending) (lab.Sandbox, error) {
	if s.await != nil {
		s.await()
	}
	return lab.Sandbox{ID: "sb1", Status: lab.SandboxReady}, nil
}

func (s *sandboxes) Act(_ context.Context, _ string, steps []json.RawMessage) (lab.RunResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.acted = append(s.acted, steps)
	if s.act != nil {
		return s.act(names(steps))
	}
	return s.judge(s.created[len(s.created)-1].Files), nil
}

func (s *sandboxes) Delete(_ context.Context, id string) (lab.Sandbox, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleted = append(s.deleted, id)
	return lab.Sandbox{ID: id, Status: lab.SandboxDeleted}, nil
}

// syncOps runs an operation's work at once and keeps its result.
type syncOps struct{ results []json.RawMessage }

func (o *syncOps) Start(ctx context.Context, user int64, kind, subject string, work operations.Work) (
	operations.Operation, error) {
	res, err := work(ctx)
	if err != nil {
		return operations.Operation{}, err
	}
	data, _ := json.Marshal(res)
	o.results = append(o.results, data)
	return operations.Operation{ID: "op", Kind: kind, Subject: subject, Status: operations.Done, Result: data}, nil
}

type events struct{ got []platform.Event }

func (e *events) Publish(_ context.Context, ev platform.Event) (platform.Event, error) {
	e.got = append(e.got, ev)
	return ev, nil
}

type world struct {
	svc    *challenge.Service
	repo   *memRepo
	boxes  *sandboxes
	ops    *syncOps
	events *events
}

// answers is a judge returning want for every case, unless the code says "wrong".
func answers(files map[string]string) lab.RunResult {
	var tests struct{ Cases []json.RawMessage }
	_ = json.Unmarshal([]byte(files["tests.json"]), &tests)
	all := twoSum().Cases
	var out strings.Builder
	for i := range tests.Cases {
		got := string(all[i].Want)
		if strings.Contains(files["solution.py"], "wrong") {
			got = "[9,9]"
		}
		out.WriteString(line(`{"i":` + string(rune('0'+i)) + `,"got":` + got + `}`))
	}
	return lab.RunResult{Metrics: map[string]float64{"judge.exit": 0, "judge.seconds": 0.4},
		Outputs: map[string]string{"judge": out.String()}}
}

func newWorld() *world {
	w := &world{repo: &memRepo{}, boxes: &sandboxes{judge: answers}, ops: &syncOps{}, events: &events{}}
	w.svc = challenge.NewService(w.repo, content{}, w.boxes, w.ops, w.events, fixedClock{})
	return w
}

func outcome(t *testing.T, op operations.Operation) challenge.Outcome {
	t.Helper()
	var o challenge.Outcome
	if err := json.Unmarshal(op.Result, &o); err != nil {
		t.Fatal(err)
	}
	return o
}

func TestARunTriesTheSamplesInAThrowawaySandbox(t *testing.T) {
	w := newWorld()
	op, err := w.svc.Run(context.Background(), 1, "dsa", "two-sum", "python", "def two_sum(n, t): ...")
	if err != nil {
		t.Fatal(err)
	}
	o := outcome(t, op)
	if op.Kind != challenge.OpRun || o.Verdict != challenge.Accepted || o.Total != 2 || len(o.Cases) != 2 ||
		o.Submission != nil || o.Language != "python" {
		t.Fatalf("%+v", o)
	}
	req := w.boxes.created[0]
	if req.Kind != "challenge" || !req.Namespace || req.Requires.Runtimes[0] != "python" ||
		req.Requires.Needs[0] != "k3s" || req.ExpiresAfter != challenge.SandboxExpiry ||
		req.Files["solution.py"] != "def two_sum(n, t): ..." || strings.Contains(req.Files["tests.json"], "want") {
		t.Fatalf("%+v", req)
	}
	if len(w.boxes.deleted) != 1 || len(w.repo.subs) != 0 || len(w.events.got) != 0 {
		t.Fatalf("deleted %v, recorded %v", w.boxes.deleted, w.repo.subs)
	}
}

func TestSubmissionsAreRecordedAndTheFirstAcceptedEarnsTheXP(t *testing.T) {
	w := newWorld()
	ctx := context.Background()
	op, _ := w.svc.Submit(ctx, 1, "dsa", "two-sum", "python", "wrong")
	if o := outcome(t, op); o.Verdict != challenge.WrongAnswer || o.Total != 3 || len(o.Cases) != 1 || o.XP != 0 ||
		*o.Submission != 1 {
		t.Fatalf("%+v", o)
	}
	if sol, err := w.svc.Solution(ctx, 1, "dsa", "two-sum"); err != nil || sol["python"] != "py" {
		t.Fatalf("open before any accepted submission: %v %v", sol, err)
	}
	op, _ = w.svc.Submit(ctx, 1, "dsa", "two-sum", "python", "right")
	if o := outcome(t, op); o.Verdict != challenge.Accepted || o.XP != 50 {
		t.Fatalf("%+v", o)
	}
	op, _ = w.svc.Submit(ctx, 1, "dsa", "two-sum", "python", "right again")
	if o := outcome(t, op); o.XP != 0 {
		t.Fatalf("XP once: %+v", o)
	}
	kinds := []string{}
	for _, e := range w.events.got {
		kinds = append(kinds, e.Kind)
	}
	if strings.Join(kinds, ",") != "challenge.submitted,challenge.accepted,challenge.accepted" ||
		w.events.got[1].Subject != "dsa/two-sum" {
		t.Fatalf("%v", kinds)
	}
	subs, _ := w.svc.Submissions(ctx, 1, "dsa", "two-sum")
	if len(subs) != 3 || subs[0].Code != "right again" || subs[2].Hash != "H1" {
		t.Fatalf("%+v", subs)
	}
	sol, err := w.svc.Solution(ctx, 1, "dsa", "two-sum")
	if err != nil || sol["go"] != "go" || sol["python"] != "py" {
		t.Fatalf("%v %v", sol, err)
	}
	if accepted, _ := w.svc.Accepted(ctx, 1); len(accepted) != 2 {
		t.Fatalf("%+v", accepted)
	}
}

func TestWhatOpsForgeCannotJudgeIsNotRecorded(t *testing.T) {
	w := newWorld()
	w.boxes.judge = func(map[string]string) lab.RunResult {
		return lab.RunResult{Error: "program: the pod did not start in 120s"}
	}
	op, _ := w.svc.Submit(context.Background(), 1, "dsa", "two-sum", "go", "package main")
	if o := outcome(t, op); o.Verdict != challenge.Error || !strings.Contains(o.Error, "did not start") ||
		o.Submission != nil {
		t.Fatalf("%+v", o)
	}
	if len(w.repo.subs) != 0 || len(w.boxes.deleted) != 1 {
		t.Fatalf("%+v", w.repo.subs)
	}
}

func TestRefusals(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name         string
		course, item string
		lang, code   string
		refuse       error
		want         error
	}{
		{"unknown item", "dsa", "nope", "python", "", nil, catalog.ErrNotFound},
		{"a lecture", "dsa", "intro", "python", "", nil, challenge.ErrNotACodeChallenge},
		{"a manifest challenge", "dsa", "pods", "python", "", nil, challenge.ErrWrongKind},
		{"another language", "dsa", "two-sum", "ruby", "", nil, challenge.ErrLanguage},
		{"too much code", "dsa", "two-sum", "go", strings.Repeat("x", challenge.MaxCode+1), nil,
			challenge.ErrCodeTooLarge},
		{"lab busy", "dsa", "two-sum", "go", "", lab.ErrBusy, challenge.ErrBusy},
		{"lab down", "dsa", "two-sum", "go", "", lab.ErrLabDown, challenge.ErrLabDown},
		{"offline", "dsa", "two-sum", "go", "", lab.ErrOffline, challenge.ErrOffline},
		{"no runtime", "dsa", "two-sum", "go", "", &lab.UnmetError{Unmet: []string{"runtime go"}},
			challenge.ErrUnavailable},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld()
			w.boxes.refuse = c.refuse
			if _, err := w.svc.Run(ctx, 1, c.course, c.item, c.lang, c.code); !errors.Is(err, c.want) {
				t.Fatalf("%v", err)
			}
			if len(w.ops.results) != 0 {
				t.Fatal("an operation started")
			}
		})
	}
}

// cluster answers a manifest judging: the dry runs and the apply exit with exit (kubectl's words in out), the
// wait reports ready, the diagnosis says why not, and probe n passes unless it is in failing.
func cluster(w *world, exit float64, out string, ready bool, failing ...int) {
	w.boxes.act = func(steps []string) (lab.RunResult, error) {
		res := lab.RunResult{Metrics: map[string]float64{}, Outputs: map[string]string{}}
		for _, name := range steps {
			switch {
			case strings.HasPrefix(name, "dry-") || name == "apply":
				res.Metrics[name+".exit"], res.Outputs[name] = exit, out
				res.Metrics[name+".seconds"] = 1.5
			case name == "ready":
				res.Metrics["ready.ok"] = map[bool]float64{true: 1}[ready]
				res.Metrics["ready.seconds"] = 4
			case name == "diagnose":
				res.Outputs["diagnose"] = "web 0/1 ImagePullBackOff"
			}
		}
		return res, nil
	}
	w.boxes.probe = func(n int) (lab.ProbeResult, error) {
		if slices.Contains(failing, n) {
			got := 0.0
			return lab.ProbeResult{Results: []lab.Expectation{{Metric: "x.exit", Want: "== 0", Got: &got,
				Checked: true}}}, nil
		}
		return lab.ProbeResult{Passed: true}, nil
	}
}

var podFiles = map[string]string{"pod.yaml": pod, "svc.yaml": "apiVersion: v1\nkind: Service\nmetadata: {name: s}\n"}

func TestManifestRunDryRunsEachFile(t *testing.T) {
	w := newWorld()
	cluster(w, 0, "created (server dry run)", true)
	op, err := w.svc.RunFiles(context.Background(), 1, "dsa", "pods", podFiles)
	if err != nil {
		t.Fatal(err)
	}
	o := outcome(t, op)
	if op.Kind != challenge.OpRun || o.Verdict != challenge.Accepted || len(o.Files) != 2 || o.Submission != nil {
		t.Fatalf("%+v", o)
	}
	if got := names(w.boxes.acted[0]); !slices.Equal(got, []string{"dry-0", "dry-1"}) {
		t.Fatalf("steps %v", got)
	}
	if len(w.boxes.deleted) != 1 || len(w.repo.subs) != 0 {
		t.Fatalf("deleted %v, recorded %v", w.boxes.deleted, w.repo.subs)
	}
}

func TestManifestRunShowsKubectlsError(t *testing.T) {
	w := newWorld()
	cluster(w, 1, `error: unknown field "spec.contaner"`, true)
	op, _ := w.svc.RunFiles(context.Background(), 1, "dsa", "pods", podFiles)
	if o := outcome(t, op); o.Verdict != challenge.InvalidManifest || !strings.Contains(o.Files[0].Output, "contaner") {
		t.Fatalf("%+v", o)
	}
}

func TestManifestGuardRefusesBeforeSandbox(t *testing.T) {
	w := newWorld()
	_, err := w.svc.SubmitFiles(context.Background(), 1, "dsa", "pods",
		map[string]string{"pod.yaml": "apiVersion: v1\nkind: Namespace\nmetadata: {name: x}\n"})
	if !errors.Is(err, challenge.ErrInvalidManifest) || len(w.boxes.created) != 0 || len(w.ops.results) != 0 {
		t.Fatalf("%v, %d sandboxes", err, len(w.boxes.created))
	}
}

func TestManifestSubmitAccepted(t *testing.T) {
	w := newWorld()
	cluster(w, 0, "pod/web created", true)
	op, err := w.svc.SubmitFiles(context.Background(), 1, "dsa", "pods", podFiles)
	if err != nil {
		t.Fatal(err)
	}
	o := outcome(t, op)
	if op.Kind != challenge.OpSubmit || o.Verdict != challenge.Accepted || o.Passed != 2 || o.XP != 50 ||
		o.Submission == nil || o.Seconds != 5.5 {
		t.Fatalf("%+v", o)
	}
	req := w.boxes.created[0]
	setup := names(req.Setup)
	if req.Kind != "challenge" || !req.Namespace || len(req.Requires.Runtimes) != 0 || req.Requires.Needs[0] != "k3s" ||
		req.Files["web.yaml"] == "" || req.Files["pod.yaml"] != pod || len(setup) != 3 ||
		!strings.Contains(string(req.Setup[0]), "enforce=baseline") || !strings.Contains(string(req.Setup[2]), "web.yaml") {
		t.Fatalf("sandbox %+v (setup %s)", req, req.Setup)
	}
	if got := [][]string{names(w.boxes.acted[0]), names(w.boxes.acted[1])}; got[0][0] != "apply" || got[1][0] != "ready" {
		t.Fatalf("actions %v", got)
	}
	sub := w.repo.subs[0]
	if sub.Language != challenge.LanguageYAML || sub.Code != "" || sub.Files["svc.yaml"] == "" || sub.Hash != "H2" ||
		len(w.boxes.deleted) != 1 || w.events.got[0].Kind != challenge.KindAccepted {
		t.Fatalf("recorded %+v, events %+v", sub, w.events.got)
	}
	if sol, err := w.svc.Solution(context.Background(), 1, "dsa", "pods"); err != nil || sol["pod.yaml"] != "solution" {
		t.Fatalf("a manifest challenge's solution is its files: %v %v", sol, err)
	}
}

func TestManifestSubmitWrongAnswer(t *testing.T) {
	w := newWorld()
	cluster(w, 0, "", true, 1)
	op, _ := w.svc.SubmitFiles(context.Background(), 1, "dsa", "pods", podFiles)
	o := outcome(t, op)
	if o.Verdict != challenge.WrongAnswer || o.Passed != 1 || len(w.boxes.probed) != 2 || o.XP != 0 ||
		o.Tests[1].Status != challenge.TestFailed || len(w.repo.subs) != 1 || len(w.boxes.deleted) != 1 {
		t.Fatalf("%+v", o)
	}
}

func TestManifestSubmitTimeLimit(t *testing.T) {
	w := newWorld()
	cluster(w, 0, "", false)
	op, _ := w.svc.SubmitFiles(context.Background(), 1, "dsa", "pods", podFiles)
	o := outcome(t, op)
	if o.Verdict != challenge.TimeLimitExceeded || o.Output != "web 0/1 ImagePullBackOff" || len(w.boxes.probed) != 0 ||
		names(w.boxes.acted[2])[0] != "diagnose" || len(w.boxes.deleted) != 1 {
		t.Fatalf("%+v", o)
	}
}

func TestManifestSubmitApplyFails(t *testing.T) {
	w := newWorld()
	cluster(w, 1, `error: no matches for kind "Pdo"`, true)
	op, _ := w.svc.SubmitFiles(context.Background(), 1, "dsa", "pods", podFiles)
	o := outcome(t, op)
	if o.Verdict != challenge.InvalidManifest || !strings.Contains(o.Output, "Pdo") || len(w.boxes.acted) != 1 ||
		len(w.repo.subs) != 1 || len(w.boxes.deleted) != 1 {
		t.Fatalf("%+v", o)
	}
}

func TestManifestSubmitOpsForgeFails(t *testing.T) {
	w := newWorld()
	cluster(w, 0, "", true)
	act := w.boxes.act
	w.boxes.act = func(steps []string) (lab.RunResult, error) {
		if steps[0] == "ready" {
			return lab.RunResult{}, lab.ErrBusy
		}
		return act(steps)
	}
	op, _ := w.svc.SubmitFiles(context.Background(), 1, "dsa", "pods", podFiles)
	if o := outcome(t, op); o.Verdict != challenge.Error || o.Submission != nil || len(w.repo.subs) != 0 ||
		len(w.boxes.deleted) != 1 {
		t.Fatalf("%+v", o)
	}
}

func TestHintsReduceXP(t *testing.T) {
	w := newWorld()
	ctx := context.Background()
	for i, want := range []string{"look at the kind", "look at the name"} {
		n, text, err := w.svc.OpenHint(ctx, 1, "dsa", "pods")
		if err != nil || n != i || text != want {
			t.Fatalf("hint %d: %d %q %v", i, n, text, err)
		}
	}
	if _, _, err := w.svc.OpenHint(ctx, 1, "dsa", "pods"); !errors.Is(err, challenge.ErrNoMoreHints) {
		t.Fatal(err)
	}
	if got, err := w.svc.HintsOpened(ctx, 1, "dsa", "pods"); err != nil ||
		!slices.Equal(got, []string{"look at the kind", "look at the name"}) {
		t.Fatalf("%q %v", got, err)
	}
	cluster(w, 0, "", true)
	op, _ := w.svc.SubmitFiles(ctx, 1, "dsa", "pods", podFiles)
	if o := outcome(t, op); o.XP != 40 { // 50 less 2 hints at 0.1 each
		t.Fatalf("%+v", o)
	}
	op, _ = w.svc.SubmitFiles(ctx, 1, "dsa", "pods", podFiles)
	if o := outcome(t, op); o.XP != 0 {
		t.Fatalf("XP once: %+v", o)
	}
	if _, _, err := w.svc.OpenHint(ctx, 1, "dsa", "two-sum"); !errors.Is(err, challenge.ErrNoMoreHints) {
		t.Fatalf("a challenge without hints: %v", err)
	}
}

func TestHintXPIsTheLabsRule(t *testing.T) {
	for _, c := range []struct {
		xp, hints int
		penalty   float64
		want      int
	}{{50, 0, 0.1, 50}, {50, 2, 0.1, 40}, {50, 9, 0.1, 25}, {75, 1, 0.1, 68}, {100, 1, 0.25, 75}} {
		if got := challenge.HintXP(c.xp, c.hints, c.penalty); got != c.want {
			t.Errorf("%+v: %d", c, got)
		}
	}
}

func TestWrongKind(t *testing.T) {
	w := newWorld()
	ctx := context.Background()
	if _, err := w.svc.Submit(ctx, 1, "dsa", "pods", "python", "x"); !errors.Is(err, challenge.ErrWrongKind) {
		t.Fatal(err)
	}
	if _, err := w.svc.SubmitFiles(ctx, 1, "dsa", "two-sum", podFiles); !errors.Is(err, challenge.ErrWrongKind) {
		t.Fatal(err)
	}
	if _, err := w.svc.RunFiles(ctx, 1, "dsa", "intro", podFiles); !errors.Is(err, challenge.ErrNotACodeChallenge) {
		t.Fatalf("a lecture: %v", err)
	}
}

func TestOneChallengeAtATimePerLearner(t *testing.T) {
	w := newWorld()
	cluster(w, 0, "", true)
	ctx := context.Background()
	var meanwhile []error
	w.boxes.await = func() {
		w.boxes.await = nil // the inner calls run normally
		_, err := w.svc.SubmitFiles(ctx, 1, "dsa", "pods", podFiles)
		meanwhile = append(meanwhile, err)
		_, err = w.svc.Run(ctx, 1, "dsa", "two-sum", "python", "def two_sum(n, t): ...")
		meanwhile = append(meanwhile, err)
		_, err = w.svc.RunFiles(ctx, 2, "dsa", "pods", podFiles) // another learner
		meanwhile = append(meanwhile, err)
	}
	if _, err := w.svc.RunFiles(ctx, 1, "dsa", "pods", podFiles); err != nil {
		t.Fatal(err)
	}
	if len(meanwhile) != 3 || !errors.Is(meanwhile[0], challenge.ErrBusy) || !errors.Is(meanwhile[1], challenge.ErrBusy) ||
		meanwhile[2] != nil {
		t.Fatalf("while one runs: %v", meanwhile)
	}
	if len(w.boxes.created) != 2 {
		t.Fatalf("refused requests made sandboxes: %d", len(w.boxes.created))
	}
	if _, err := w.svc.SubmitFiles(ctx, 1, "dsa", "pods", podFiles); err != nil {
		t.Fatalf("after it ended: %v", err)
	}
	w.boxes.refuse = challenge.ErrOffline
	if _, err := w.svc.RunFiles(ctx, 1, "dsa", "pods", podFiles); err == nil {
		t.Fatal("refused")
	}
	w.boxes.refuse = nil
	if _, err := w.svc.RunFiles(ctx, 1, "dsa", "pods", podFiles); err != nil {
		t.Fatalf("after a refusal: %v", err)
	}
}
