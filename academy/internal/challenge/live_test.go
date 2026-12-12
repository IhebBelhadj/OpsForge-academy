package challenge_test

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
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/challenge"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/compiler"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/lab"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/livelab"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/operations"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/opsforgeapi"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/platform"
)

// liveUser marks the sandboxes this test makes (their label names the user).
const liveUser = 4242

// packs is the Content port over compiled packs: their challenges by "<pack>/<id>" (the course argument names the
// pack, so two packs may share an id), their packs' documents.
type packs struct {
	challenges map[string]json.RawMessage
	pack       map[string]string // "<pack>/<id>" -> pack id
	packs      map[string]json.RawMessage
}

func (p packs) Content(_ context.Context, pack, id string) (catalog.ItemRef, catalog.Entry, error) {
	raw, ok := p.challenges[pack+"/"+id]
	if !ok {
		return catalog.ItemRef{}, catalog.Entry{}, catalog.ErrNotFound
	}
	return catalog.ItemRef{ID: id, Type: catalog.ItemChallenge, Hash: "live"},
		catalog.Entry{Kind: catalog.KindChallenge, Key: id, PackID: pack, Doc: raw}, nil
}

func (p packs) Entry(_ context.Context, _ catalog.Kind, key string) (catalog.Entry, error) {
	raw, ok := p.packs[key]
	if !ok {
		return catalog.Entry{}, catalog.ErrNotFound
	}
	return catalog.Entry{Kind: catalog.KindPack, Key: key, Doc: raw}, nil
}

// compiled reads every manifest challenge of the packs in dirs (checked by the real API's validate-steps).
func compiled(t *testing.T, client *opsforgeapi.Client, dirs ...string) packs {
	t.Helper()
	out := packs{challenges: map[string]json.RawMessage{}, pack: map[string]string{}, packs: map[string]json.RawMessage{}}
	for _, dir := range dirs {
		bundle, err := compiler.NewService(dir, client, platform.SystemClock{}).Compile(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Errors []any
			Packs  []map[string]json.RawMessage
		}
		if err := json.Unmarshal(bundle, &doc); err != nil || len(doc.Errors) > 0 {
			t.Fatalf("%s: %v %v", dir, doc.Errors, err)
		}
		for _, p := range doc.Packs {
			var id string
			_ = json.Unmarshal(p["id"], &id)
			out.packs[id] = mustJSON(t, map[string]json.RawMessage{"hint_penalty": p["hint_penalty"]})
			var chs []json.RawMessage
			_ = json.Unmarshal(p["challenges"], &chs)
			for _, raw := range chs {
				if d, err := challenge.Decode(raw); err != nil || !d.IsManifest() {
					continue
				}
				var meta struct{ ID string }
				_ = json.Unmarshal(raw, &meta)
				out.challenges[id+"/"+meta.ID], out.pack[id+"/"+meta.ID] = raw, id
			}
		}
	}
	return out
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// liveClient is a client of the real API named by ACADEMY_OPSFORGE_URL and ACADEMY_OPSFORGE_TOKEN_FILE (skipped
// without), with the lab's timeouts.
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

// TestThePacksManifestChallenges judges every manifest challenge of the real packs (../labs) and the demo pack on
// the live lab: the reference solution is accepted, the starter is not; Pod Security refuses a privileged pod the
// guard lets through; no sandbox is left behind. Skipped without a real API.
func TestThePacksManifestChallenges(t *testing.T) {
	client := liveClient(t)
	content := compiled(t, client, "../../../labs", "../../testdata/packs")
	if len(content.challenges) == 0 {
		t.Fatal("no manifest challenge in the packs")
	}
	w := &world{repo: &memRepo{}, ops: &syncOps{}, events: &events{}}
	w.svc = challenge.NewService(w.repo, content, client.Sandboxes(), w.ops, w.events, platform.SystemClock{})
	ctx := context.Background()
	// the lab runs one sandbox with faults at a time: wait while another test package's holds it
	whenFree := func(t *testing.T, call func() (operations.Operation, error)) operations.Operation {
		t.Helper()
		for deadline := time.Now().Add(15 * time.Minute); ; time.Sleep(5 * time.Second) {
			op, err := call()
			if err == nil {
				return op
			}
			if !errors.Is(err, challenge.ErrBusy) || time.Now().After(deadline) {
				t.Fatal(err)
			}
		}
	}
	// key is "<pack>/<id>": the pack goes as the course
	submit := func(t *testing.T, key string, files map[string]string) challenge.Outcome {
		t.Helper()
		start := time.Now()
		pack, id, _ := strings.Cut(key, "/")
		op := whenFree(t, func() (operations.Operation, error) {
			return w.svc.SubmitFiles(ctx, liveUser, pack, id, files)
		})
		o := outcome(t, op)
		t.Logf("%s: %s in %.1f s (ready in %.1f s)", key, o.Verdict, time.Since(start).Seconds(), o.Seconds)
		return o
	}
	for key, raw := range content.challenges {
		d, _ := challenge.Decode(raw)
		var meta struct{ Starter map[string]string }
		_ = json.Unmarshal(raw, &meta)
		t.Run(key, func(t *testing.T) {
			start := time.Now()
			pack, item, _ := strings.Cut(key, "/")
			op := whenFree(t, func() (operations.Operation, error) {
				return w.svc.RunFiles(ctx, liveUser, pack, item, d.Solution)
			})
			if o := outcome(t, op); o.Verdict != challenge.Accepted {
				t.Fatalf("the solution's dry run: %+v", o)
			}
			t.Logf("%s: run in %.1f s", key, time.Since(start).Seconds())
			if o := submit(t, key, d.Solution); o.Verdict != challenge.Accepted {
				t.Fatalf("the solution: %+v", o)
			}
			if o := submit(t, key, meta.Starter); o.Verdict == challenge.Accepted {
				t.Fatalf("the starter is accepted: %+v", o)
			}
		})
	}
	t.Run("pod security", func(t *testing.T) {
		var id string
		for k := range content.challenges {
			id = k
			break
		}
		d, _ := challenge.Decode(content.challenges[id])
		files := map[string]string{d.Files[0]: "apiVersion: v1\nkind: Pod\nmetadata:\n  name: root\nspec:\n" +
			"  containers:\n    - name: root\n      image: traefik/whoami\n      securityContext: {privileged: true}\n"}
		o := submit(t, id, files)
		if o.Verdict != challenge.InvalidManifest || !strings.Contains(o.Output, "violates PodSecurity") {
			t.Fatalf("a privileged pod: %+v", o)
		}
	})
	t.Run("the learner's account", func(t *testing.T) {
		// past the guard, the API server is the boundary: the learner's files are applied as the namespace's admin
		boxes := client.Sandboxes()
		var p lab.Pending
		for deadline := time.Now().Add(15 * time.Minute); ; time.Sleep(5 * time.Second) {
			var err error
			p, err = boxes.Create(ctx, lab.SandboxRequest{Kind: "challenge", Label: fmt.Sprintf("account check, user %d",
				liveUser), Requires: lab.Requires{Needs: []string{"k3s"}}, Namespace: true, Setup: challenge.CapSteps(),
				ExpiresAfter: 600})
			if err == nil {
				break
			}
			if !errors.Is(err, lab.ErrBusy) || time.Now().After(deadline) {
				t.Fatal(err)
			}
		}
		defer func() { _, _ = boxes.Delete(context.WithoutCancel(ctx), p.Sandbox) }()
		if sb, err := boxes.Await(ctx, p); err != nil || sb.Status != lab.SandboxReady {
			t.Fatalf("%+v %v", sb, err)
		}
		as := "opsforge kubectl --as=system:serviceaccount:${ns}:academy-cap "
		run := func(name, cmd string) json.RawMessage {
			return mustJSON(t, map[string]any{"name": name, "run": map[string]any{"cmd": cmd}})
		}
		res, err := boxes.Act(ctx, p.Sandbox, []json.RawMessage{
			run("crb", as+"create clusterrolebinding academy-escape --clusterrole=cluster-admin --group=system:serviceaccounts 2>&1"),
			run("relabel", as+"label namespace ${ns} pod-security.kubernetes.io/enforce=privileged --overwrite 2>&1"),
			run("quota", as+"delete resourcequota academy-cap 2>&1"),
			run("role", as+"create role learner --verb=get,list --resource=pods,services 2>&1"),
			run("binding", as+"create rolebinding learner --role=learner --serviceaccount=${ns}:default 2>&1"),
			run("deploy", as+"create deployment web --image=traefik/whoami 2>&1"),
		})
		if err != nil {
			t.Fatal(err)
		}
		for name, refused := range map[string]bool{"crb": true, "relabel": true, "quota": true, "role": false,
			"binding": false, "deploy": false} {
			if got := res.Metrics[name+".exit"] != 0; got != refused {
				t.Errorf("%s: refused = %v, want %v: %s", name, got, refused, res.Outputs[name])
			}
		}
	})
	if left := ours(t); len(left) > 0 {
		t.Fatalf("sandboxes left behind: %v", left)
	}
}
