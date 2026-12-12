package labsession_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IhebBelhadj/opsforge-academy/academy/internal/catalog"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/compiler"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/lab"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/labsession"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/livelab"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/opsforgeapi"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/platform"
)

// liveUser marks the sandboxes this test makes (their label names the user).
const liveUser = 4243

// TestThePacksLabs replays, on the live lab, every lab whose steps all carry a solution (../labs, or the folder
// ACADEMY_LIVE_CONTENT names): in a sandbox made as for a learner, each probe step's check must fail before its
// solution runs and pass after it; quiz steps have nothing to run. Everything the lab printed is logged, so texts
// can be compared with it. One subtest per lab: -run 'TestThePacksLabs/<lab>'. Skipped without a real API.
func TestThePacksLabs(t *testing.T) {
	client := liveClient(t)
	dir := os.Getenv("ACADEMY_LIVE_CONTENT")
	if dir == "" {
		dir = "../../../labs"
	}
	labs := compiledLabs(t, client, dir)
	sandboxes := client.Sandboxes()
	ctx := context.Background()
	for _, def := range labs {
		t.Run(def.ID, func(t *testing.T) {
			start := time.Now()
			sb := create(t, sandboxes, def)
			defer func() {
				if _, err := sandboxes.Delete(context.WithoutCancel(ctx), sb.ID); err != nil {
					t.Errorf("delete %s: %v", sb.ID, err)
				}
			}()
			t.Logf("%s: ready in %.1f s (sandbox %s, namespace %s)", def.ID, time.Since(start).Seconds(), sb.ID, deref(sb.Namespace))
			for _, step := range def.Steps {
				at := time.Now()
				probe := step.Check.Type == labsession.CheckProbe
				if probe {
					if res := check(t, sandboxes, sb.ID, step, "before"); res.Passed {
						t.Fatalf("step %s passes before its solution ran", step.ID)
					}
				}
				if step.Check.Type == labsession.CheckQuiz {
					t.Logf("step %s: quiz, answer %d", step.ID, step.Check.Answer)
				}
				if len(step.Solution) > 0 {
					res, err := sandboxes.Act(ctx, sb.ID, named(t, step.ID, step.Solution))
					if err != nil {
						t.Fatalf("step %s: solution: %v", step.ID, err)
					}
					for name, out := range res.Outputs {
						t.Logf("step %s: %s printed:\n%s", step.ID, name, out)
					}
					if res.Error != "" {
						t.Fatalf("step %s: solution failed: %s\n%s", step.ID, res.Error, strings.Join(res.Log, "\n"))
					}
				}
				if probe {
					if res := check(t, sandboxes, sb.ID, step, "after"); !res.Passed {
						t.Fatalf("step %s fails after its solution ran", step.ID)
					}
				}
				t.Logf("step %s: %.1f s", step.ID, time.Since(at).Seconds())
			}
			t.Logf("%s: passed in %.1f s", def.ID, time.Since(start).Seconds())
		})
	}
	if left := ours(t); len(left) > 0 {
		t.Fatalf("sandboxes left behind: %v", left)
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// compiledLabs decodes every lab of the packs in dir whose steps all have a solution (steps checked by the API).
func compiledLabs(t *testing.T, client *opsforgeapi.Client, dir string) []labsession.Definition {
	t.Helper()
	bundle, err := compiler.NewService(dir, client, platform.SystemClock{}).Compile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Errors []any
		Packs  []struct {
			ID          string
			HintPenalty json.RawMessage `json:"hint_penalty"`
			Labs        []json.RawMessage
		}
	}
	if err := json.Unmarshal(bundle, &doc); err != nil || len(doc.Errors) > 0 {
		t.Fatalf("%s: %v %v", dir, doc.Errors, err)
	}
	var out []labsession.Definition
	for _, p := range doc.Packs {
		pack := catalog.Entry{Kind: catalog.KindPack, Key: p.ID, Doc: json.RawMessage(`{"hint_penalty":` + string(p.HintPenalty) + `}`)}
		for _, raw := range p.Labs {
			var meta struct {
				ID          string
				ContentHash string `json:"content_hash"`
			}
			_ = json.Unmarshal(raw, &meta)
			def, err := labsession.Decode(catalog.Entry{Kind: catalog.KindLab, Key: meta.ID, Hash: meta.ContentHash, PackID: p.ID, Doc: raw}, pack)
			if err != nil {
				t.Fatal(err)
			}
			if solved(def) {
				out = append(out, def)
			}
		}
	}
	return out
}

// solved: every step can be passed by replaying it (a solution, or a quiz's known answer).
func solved(def labsession.Definition) bool {
	for _, s := range def.Steps {
		if len(s.Solution) == 0 && s.Check.Type != labsession.CheckQuiz {
			return false
		}
	}
	return len(def.Steps) > 0
}

// create makes the lab's sandbox as for a learner, waiting while another sandbox with faults holds the lab.
func create(t *testing.T, sandboxes opsforgeapi.Sandboxes, def labsession.Definition) lab.Sandbox {
	t.Helper()
	ctx := context.Background()
	for deadline := time.Now().Add(15 * time.Minute); ; time.Sleep(5 * time.Second) {
		pending, err := sandboxes.Create(ctx, def.SandboxRequest(liveUser))
		if errors.Is(err, lab.ErrBusy) && time.Now().Before(deadline) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		sb, err := sandboxes.Await(ctx, pending)
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		return sb
	}
}

// check probes a step and logs what it measured.
func check(t *testing.T, sandboxes opsforgeapi.Sandboxes, id string, step labsession.Step, when string) lab.ProbeResult {
	t.Helper()
	res, err := sandboxes.Probe(context.Background(), id, *step.Check.Probe)
	if err != nil {
		t.Fatalf("step %s: probe %s: %v", step.ID, when, err)
	}
	var got []string
	for _, r := range res.Results {
		measured := "nothing"
		if r.Got != nil {
			measured = fmt.Sprint(*r.Got)
		}
		got = append(got, fmt.Sprintf("%s %s: got %s, passed %v", r.Metric, r.Want, measured, r.Passed))
	}
	t.Logf("step %s %s its solution: passed %v %s %s", step.ID, when, res.Passed, strings.Join(got, "; "), res.Error)
	return res
}

// named gives every unnamed run step of a solution a name, so OpsForge returns what it printed.
func named(t *testing.T, stepID string, steps []json.RawMessage) []json.RawMessage {
	t.Helper()
	out := make([]json.RawMessage, len(steps))
	for i, raw := range steps {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		if _, ok := m["run"]; ok && m["name"] == nil {
			m["name"] = fmt.Sprintf("%s-%d", stepID, i+1)
		}
		data, _ := json.Marshal(m)
		out[i] = data
	}
	return out
}

func liveClient(t *testing.T) *opsforgeapi.Client {
	t.Helper()
	url, tokenFile := os.Getenv("ACADEMY_OPSFORGE_URL"), os.Getenv("ACADEMY_OPSFORGE_TOKEN_FILE")
	if url == "" || tokenFile == "" {
		t.Skip("no OpsForge API: set ACADEMY_OPSFORGE_URL and ACADEMY_OPSFORGE_TOKEN_FILE")
	}
	livelab.Lock(t) // one package's live tests at a time: OpsForge runs one lab job at a time
	c, err := opsforgeapi.New(url, opsforgeapi.TokenFile(tokenFile), 30*time.Second, 20*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if ca := os.Getenv("ACADEMY_OPSFORGE_CA_FILE"); ca != "" {
		if err := c.TrustCA(ca); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

// ours lists the sandboxes this test made that are still there.
func ours(t *testing.T) []string {
	t.Helper()
	token, err := os.ReadFile(os.Getenv("ACADEMY_OPSFORGE_TOKEN_FILE"))
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet,
		strings.TrimRight(os.Getenv("ACADEMY_OPSFORGE_URL"), "/")+"/v1/sandboxes", nil)
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(token)))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var doc struct {
		Sandboxes []struct{ ID, Label string }
	}
	if err := json.NewDecoder(res.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	var left []string
	for _, sb := range doc.Sandboxes {
		if strings.HasSuffix(sb.Label, fmt.Sprintf("user %d", liveUser)) {
			left = append(left, sb.ID+" "+sb.Label)
		}
	}
	return left
}
