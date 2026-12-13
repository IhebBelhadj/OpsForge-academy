package httpapi_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/IhebBelhadj/opsforge-academy/academy/internal/httpapi"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/opsforgeapi/opsforgefake"
)

const (
	runsOp        = "/api/v1/courses/{course}/items/{item}/runs"
	submissionsOp = "/api/v1/courses/{course}/items/{item}/submissions"
	solutionOp    = "/api/v1/courses/{course}/items/{item}/solution"
	sumItem       = "/api/v1/courses/k8s-intro/items/sum"
)

// judged posts code to runs or submissions and reads the finished operation's outcome.
func judged(t *testing.T, w *world, b *browser, what, op, body string) httpapi.ChallengeOutcome {
	t.Helper()
	rec := post(t, b, sumItem+"/"+what, op, body)
	if rec.Code != 202 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	w.wait(t)
	done := get(t, b, "/api/v1/operations/"+decode[httpapi.Operation](t, rec.Body.Bytes()).Id, opOp)
	got := decode[httpapi.Operation](t, done.Body.Bytes())
	if got.Status != "done" || got.Result == nil {
		t.Fatalf("%s", done.Body)
	}
	out, err := got.Result.AsChallengeOutcome()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestACodingChallengeIsShownWithItsExamplesOnly(t *testing.T) {
	w := newCodeWorld(t)
	b := signIn(t, apiServer(t, w.deps))
	rec := get(t, b, sumItem, "/api/v1/courses/{course}/items/{item}")
	c := decode[httpapi.Item](t, rec.Body.Bytes()).Challenge
	if rec.Code != 200 || c == nil || c.Code == nil || c.Code.Function != "add" || c.Code.Cases != 2 ||
		len(c.Code.Examples) != 1 || len(c.Code.Languages) != 2 || c.Starter["solution.py"] == "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestTheSolutionIsOpenBeforeAnySubmission(t *testing.T) {
	w := newCodeWorld(t)
	b := signIn(t, apiServer(t, w.deps))
	rec := get(t, b, sumItem+"/solution", solutionOp)
	if rec.Code != 200 || decode[httpapi.Solution](t, rec.Body.Bytes()).Files["python"] == "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestRunSubmitAndTheSolution(t *testing.T) {
	w := newCodeWorld(t)
	b := signIn(t, apiServer(t, w.deps))
	run := judged(t, w, b, "runs", runsOp, `{"language":"python","code":"def add(a, b):\n    return a + b\n"}`)
	if run.Verdict != "accepted" || run.Total != 1 || len(run.Cases) != 1 || run.Submission != nil ||
		run.Output != "print from the program" {
		t.Fatalf("%+v %s", run, deref(run.Error))
	}
	wrong := judged(t, w, b, "submissions", submissionsOp, `{"language":"python","code":"wrong"}`)
	if wrong.Verdict != "wrong_answer" || wrong.Total != 2 || len(wrong.Cases) != 1 || wrong.Submission == nil {
		t.Fatalf("%+v", wrong)
	}
	right := judged(t, w, b, "submissions", submissionsOp, `{"language":"python","code":"def add(a, b): return a+b"}`)
	if right.Verdict != "accepted" || right.Xp != 30 || len(right.Cases) != 0 {
		t.Fatalf("%+v", right)
	}
	rec := get(t, b, sumItem+"/submissions", submissionsOp)
	list := decode[httpapi.SubmissionList](t, rec.Body.Bytes())
	if rec.Code != 200 || len(list.Submissions) != 2 || list.Submissions[0].Verdict != "accepted" ||
		deref(list.Submissions[1].Code) != "wrong" || list.Submissions[1].Result.Cases[0].N != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = get(t, b, sumItem+"/solution", solutionOp)
	if sol := decode[httpapi.Solution](t, rec.Body.Bytes()); rec.Code != 200 || sol.Files["go"] == "" ||
		sol.Files["python"] != "def add(a, b):\n    return a + b\n" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = get(t, b, "/api/v1/courses/k8s-intro/progress", "/api/v1/courses/{course}/progress")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	failed := judged(t, w, b, "submissions", submissionsOp, `{"language":"python","code":"crash"}`)
	if failed.Verdict != "error" || failed.Submission != nil || failed.Error == nil {
		t.Fatalf("%+v", failed)
	}
}

func TestCodeRefusals(t *testing.T) {
	w := newCodeWorld(t)
	b := signIn(t, apiServer(t, w.deps))
	py := `{"language":"python","code":"x"}`
	for _, c := range []struct {
		path, op, body string
		status         int
		problem        string
		setup          func()
	}{
		{"/api/v1/courses/k8s-intro/items/nope/runs", runsOp, py, 404, "/problems/not-found", nil},
		{"/api/v1/courses/k8s-intro/items/first-pod/runs", runsOp, py, 422, "/problems/wrong-request", nil},
		{"/api/v1/courses/k8s-intro/items/what-is-a-pod/runs", runsOp, py, 409, "/problems/not-a-code-challenge", nil},
		{sumItem + "/runs", runsOp, `{"language":"javascript","code":"x"}`, 422, "/problems/bad-language", nil},
		{sumItem + "/runs", runsOp, py, 409, "/problems/lab-busy", func() {
			w.opsforge.Refuse = func(json.RawMessage) *opsforgefake.Refusal {
				return &opsforgefake.Refusal{Slug: "lab-busy", Detail: "a lab runs alone"}
			}
		}},
		{sumItem + "/runs", runsOp, py, 503, "/problems/labs-offline", func() {
			w.opsforge.Refuse = nil
			w.opsforge.Offline.Store(true)
		}},
		{sumItem + "/submissions", submissionsOp, py, 503, "/problems/labs-offline", nil},
		{sumItem + "/submissions", submissionsOp, py, 409, "/problems/lab-unavailable", func() {
			w.opsforge.Offline.Store(false)
			w.opsforge.Refuse = func(json.RawMessage) *opsforgefake.Refusal {
				return &opsforgefake.Refusal{Slug: "unmet-requirements", Unmet: []string{"runtime python"}}
			}
		}},
		{"/api/v1/courses/k8s-intro/items/nope/submissions", submissionsOp, py, 404, "/problems/not-found", nil},
		{sumItem + "/submissions", submissionsOp, `{"language":"go","code":""}`, 202,
			"", func() { w.opsforge.Refuse = nil }},
		{sumItem + "/submissions", submissionsOp, `{"language":"ruby","code":"x"}`, 422, "/problems/bad-language", nil},
	} {
		if c.setup != nil {
			c.setup()
		}
		rec := post(t, b, c.path, c.op, c.body)
		if rec.Code != c.status || (c.problem != "" && decode[httpapi.Problem](t, rec.Body.Bytes()).Type != c.problem) {
			t.Errorf("%s %s: %d %s", c.path, c.body, rec.Code, rec.Body)
		}
		w.wait(t)
	}
	if rec := post(t, b, "/api/v1/courses/k8s-intro/items/first-pod/submissions", submissionsOp, py); rec.Code != 422 {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	for _, op := range []string{submissionsOp, solutionOp} {
		suffix := op[len("/api/v1/courses/{course}/items/{item}"):]
		if rec := get(t, b, "/api/v1/courses/k8s-intro/items/nope"+suffix, op); rec.Code != 404 {
			t.Errorf("%s: %d %s", op, rec.Code, rec.Body)
		}
		if rec := get(t, b, "/api/v1/courses/k8s-intro/items/what-is-a-pod"+suffix, op); rec.Code != 409 {
			t.Errorf("a lecture: %s: %d %s", op, rec.Code, rec.Body)
		}
		// a manifest challenge has submissions (none yet) and a solution, open at any time
		want := map[string]int{submissionsOp: 200, solutionOp: 200}[op]
		if rec := get(t, b, "/api/v1/courses/k8s-intro/items/first-pod"+suffix, op); rec.Code != want {
			t.Errorf("%s: %d %s", op, rec.Code, rec.Body)
		}
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

const (
	firstPod  = "/api/v1/courses/k8s-intro/items/first-pod"
	hintsOp   = "/api/v1/courses/{course}/items/{item}/hints"
	podSolved = `{"files":{"pod.yaml":"apiVersion: v1\nkind: Pod\nmetadata:\n  name: web\nspec:\n  containers: [{name: web, image: traefik/whoami}]\n"}}`
)

// cluster makes the fake OpsForge answer manifest judging: dry runs and the apply exit with exit (kubectl's words
// out), the wait reports ready, and every probe passes unless failing.
func cluster(w *world, exit float64, out string, failing bool) {
	w.opsforge.Action = func(_ string, in json.RawMessage) (any, error) {
		var doc struct{ Steps []map[string]any }
		_ = json.Unmarshal(in, &doc)
		metrics, outputs := map[string]float64{}, map[string]string{}
		for _, st := range doc.Steps {
			name, _ := st["name"].(string)
			switch {
			case strings.HasPrefix(name, "dry-") || name == "apply":
				metrics[name+".exit"], outputs[name] = exit, out
			case name == "ready":
				metrics["ready.ok"] = 1
			}
		}
		return map[string]any{"contract": 1, "metrics": metrics, "outputs": outputs, "log": []string{}, "error": nil}, nil
	}
	w.failProbes(failing)
}

// manifestJudged posts to first-pod's runs or submissions and reads the finished operation's outcome.
func manifestJudged(t *testing.T, w *world, b *browser, what, op, body string) httpapi.ChallengeOutcome {
	t.Helper()
	rec := post(t, b, firstPod+"/"+what, op, body)
	if rec.Code != 202 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	w.wait(t)
	done := get(t, b, "/api/v1/operations/"+decode[httpapi.Operation](t, rec.Body.Bytes()).Id, opOp)
	got := decode[httpapi.Operation](t, done.Body.Bytes())
	out, err := got.Result.AsChallengeOutcome()
	if got.Status != "done" || err != nil {
		t.Fatalf("%s %v", done.Body, err)
	}
	return out
}

func TestAManifestChallengeIsShownWithItsProvidedFiles(t *testing.T) {
	w := newCodeWorld(t)
	b := signIn(t, apiServer(t, w.deps))
	rec := get(t, b, "/api/v1/courses/k8s-intro/items/find-me", "/api/v1/courses/{course}/items/{item}")
	c := decode[httpapi.Item](t, rec.Body.Bytes()).Challenge
	if rec.Code != 200 || c == nil || c.Code != nil || !strings.Contains(c.Provided["web.yaml"], "kind: Deployment") ||
		c.Starter["svc.yaml"] == "" || len(c.HintsOpened) != 0 || c.Hints != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "apply -f web.yaml") || strings.Contains(rec.Body.String(), "endpointslices") {
		t.Fatalf("setup or probe steps leaked: %s", rec.Body)
	}
}

func TestManifestRunSubmitAndTheSolution(t *testing.T) {
	w := newCodeWorld(t)
	b := signIn(t, apiServer(t, w.deps))
	cluster(w, 0, "pod/web created (server dry run)", false)
	run := manifestJudged(t, w, b, "runs", runsOp, podSolved)
	if run.Verdict != "accepted" || run.Files == nil || len(*run.Files) != 1 || !(*run.Files)[0].Ok ||
		run.Language != nil || run.Submission != nil {
		t.Fatalf("%+v", run)
	}
	cluster(w, 1, `error: unknown field "spec.contaner"`, false)
	bad := manifestJudged(t, w, b, "runs", runsOp, podSolved)
	if bad.Verdict != "invalid_manifest" || !strings.Contains((*bad.Files)[0].Output, "contaner") {
		t.Fatalf("%+v", bad)
	}
	cluster(w, 0, "", true)
	wrong := manifestJudged(t, w, b, "submissions", submissionsOp, podSolved)
	if wrong.Verdict != "wrong_answer" || wrong.Tests == nil || (*wrong.Tests)[0].Status != "failed" ||
		(*wrong.Tests)[0].Expectations == nil || wrong.Submission == nil {
		t.Fatalf("%+v", wrong)
	}
	cluster(w, 0, "", false)
	right := manifestJudged(t, w, b, "submissions", submissionsOp, podSolved)
	if right.Verdict != "accepted" || right.Xp != 50 || (*right.Tests)[0].Status != "passed" {
		t.Fatalf("%+v", right)
	}
	rec := get(t, b, firstPod+"/submissions", submissionsOp)
	list := decode[httpapi.SubmissionList](t, rec.Body.Bytes())
	if rec.Code != 200 || len(list.Submissions) != 2 || list.Submissions[0].Language != "yaml" ||
		list.Submissions[0].Files == nil || (*list.Submissions[0].Files)["pod.yaml"] == "" || list.Submissions[0].Code != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = get(t, b, firstPod+"/solution", solutionOp)
	if sol := decode[httpapi.Solution](t, rec.Body.Bytes()); rec.Code != 200 ||
		!strings.Contains(sol.Files["pod.yaml"], "traefik/whoami") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestManifestRefusals(t *testing.T) {
	w := newCodeWorld(t)
	b := signIn(t, apiServer(t, w.deps))
	created := 0
	w.opsforge.Refuse = func(json.RawMessage) *opsforgefake.Refusal { created++; return nil }
	for _, c := range []struct {
		path, op, body, problem string
	}{
		{firstPod + "/submissions", submissionsOp, `{"files":{"pod.yaml":"apiVersion: v1\nkind: Namespace\nmetadata: {name: x}\n"}}`,
			"/problems/invalid-manifest"},
		{firstPod + "/runs", runsOp, `{"files":{"other.yaml":"x: 1\n"}}`, "/problems/invalid-manifest"},
		{sumItem + "/submissions", submissionsOp, podSolved, "/problems/wrong-request"},
		{firstPod + "/submissions", submissionsOp, `{"language":"python","code":"x"}`, "/problems/wrong-request"},
	} {
		rec := post(t, b, c.path, c.op, c.body)
		if p := decode[httpapi.Problem](t, rec.Body.Bytes()); rec.Code != 422 || p.Type != c.problem ||
			p.Detail == nil || *p.Detail == "" {
			t.Errorf("%s %s: %d %s", c.path, c.body, rec.Code, rec.Body)
		}
	}
	if created != 0 {
		t.Fatalf("refused requests asked for %d sandboxes", created)
	}
}

func TestChallengeHints(t *testing.T) {
	w := newCodeWorld(t)
	b := signIn(t, apiServer(t, w.deps))
	rec := post(t, b, firstPod+"/hints", hintsOp, "")
	h := decode[httpapi.ChallengeHint](t, rec.Body.Bytes())
	if rec.Code != 200 || h.Index != 0 || h.Hint != "The kind is Pod." || h.HintsUsed != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	for _, c := range []struct {
		path    string
		status  int
		problem string
	}{
		{firstPod + "/hints", 409, "/problems/no-more-hints"},
		{"/api/v1/courses/k8s-intro/items/what-is-a-pod/hints", 409, "/problems/not-a-code-challenge"},
		{"/api/v1/courses/k8s-intro/items/nope/hints", 404, "/problems/not-found"},
	} {
		rec := post(t, b, c.path, hintsOp, "")
		if rec.Code != c.status || decode[httpapi.Problem](t, rec.Body.Bytes()).Type != c.problem {
			t.Errorf("%s: %d %s", c.path, rec.Code, rec.Body)
		}
	}
	rec = get(t, b, firstPod, "/api/v1/courses/{course}/items/{item}")
	if c := decode[httpapi.Item](t, rec.Body.Bytes()).Challenge; len(c.HintsOpened) != 1 || c.HintsOpened[0] != "The kind is Pod." {
		t.Fatalf("%s", rec.Body)
	}
	cluster(w, 0, "", false)
	if right := manifestJudged(t, w, b, "submissions", submissionsOp, podSolved); right.Xp != 45 {
		t.Fatalf("one hint at the pack's 0.1: %+v", right)
	}
}
