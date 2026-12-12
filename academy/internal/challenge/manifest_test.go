package challenge_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IhebBelhadj/opsforge-academy/academy/internal/challenge"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/lab"
)

const pod = "apiVersion: v1\nkind: Pod\nmetadata:\n  name: web\nspec:\n  containers: [{name: web, image: whoami}]\n"

// manifestDef is a manifest challenge as the bundle holds it: two learner files, a provided Deployment, two tests.
func manifestDef() challenge.Def {
	probe := func(metric string) lab.ProbeRequest {
		return lab.ProbeRequest{Steps: []json.RawMessage{raw(`{"run":{"cmd":"true"},"name":"x"}`)},
			Expect: raw(`{"` + metric + `":"== 0"}`)}
	}
	return challenge.Def{Kind: challenge.KindManifest, Files: []string{"pod.yaml", "svc.yaml"}, TimeLimitS: 60, XP: 50,
		Provided: map[string]string{"web.yaml": "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: web\n"},
		Tests: []challenge.Test{{Name: "pod is ready", Probe: probe("x.exit")},
			{Name: "service answers", Probe: probe("y.exit")}}}
}

func TestDecodeManifest(t *testing.T) {
	d, err := challenge.Decode([]byte(`{"files":["pod.yaml"],"time_limit_s":60,"xp":50,"needs":["k3s"],
		"setup":[{"run":{"cmd":"true"}}],"provided":{"web.yaml":"x"},"hints":["h"],
		"tests":[{"name":"ready","action":[],"probe":{"steps":[{"run":{"cmd":"true"},"name":"p"}],
		"expect":{"p.exit":"== 0","p.value":"== 1"}}}]}`))
	if err != nil || !d.IsManifest() || d.Kind != challenge.KindManifest || len(d.Tests) != 1 || len(d.Setup) != 1 ||
		d.Provided["web.yaml"] != "x" || len(d.Hints) != 1 {
		t.Fatalf("%+v %v", d, err)
	}
	if string(d.Tests[0].Probe.Expect) != `{"p.exit":"== 0","p.value":"== 1"}` {
		t.Fatalf("expect not kept raw, in the author's order: %s", d.Tests[0].Probe.Expect)
	}
	code, err := challenge.Decode([]byte(`{"kind":"code","function":"f","languages":["go"]}`))
	if err != nil || code.IsManifest() {
		t.Fatalf("%+v %v", code, err)
	}
}

func TestGuard(t *testing.T) {
	big := "# " + strings.Repeat("x", 64*1024) + "\n" + pod
	for _, c := range []struct {
		name  string
		files map[string]string
		want  string // "" = accepted
	}{
		{"one object", map[string]string{"pod.yaml": pod}, ""},
		{"several documents and an empty one", map[string]string{"pod.yaml": pod + "---\n" +
			"apiVersion: v1\nkind: ConfigMap\nmetadata: {name: c}\n---\n", "svc.yaml": "apiVersion: v1\nkind: Service\n" +
			"metadata: {name: s}\nspec: {ports: [{port: 80}]}\n"}, ""},
		{"a headless service", map[string]string{"svc.yaml": "apiVersion: v1\nkind: Service\nmetadata: {name: s}\n" +
			"spec: {clusterIP: None}\n"}, ""},
		{"a namespace", map[string]string{"pod.yaml": strings.Replace(pod, "name: web", "name: web\n  namespace: x", 1)},
			"metadata.namespace"},
		{"a cluster-scoped kind", map[string]string{"pod.yaml": "apiVersion: v1\nkind: Namespace\nmetadata: {name: x}\n"},
			"not allowed"},
		{"a NodePort", map[string]string{"svc.yaml": "apiVersion: v1\nkind: Service\nmetadata: {name: s}\n" +
			"spec: {type: NodePort}\n"}, "ClusterIP"},
		{"an Ingress", map[string]string{"svc.yaml": "apiVersion: networking.k8s.io/v1\nkind: Ingress\n" +
			"metadata: {name: i}\n"}, "not allowed"},
		{"a ClusterRole binding", map[string]string{"pod.yaml": "apiVersion: rbac.authorization.k8s.io/v1\n" +
			"kind: RoleBinding\nmetadata: {name: b}\nroleRef: {kind: ClusterRole, name: admin}\n"}, "Role"},
		{"a subject of another namespace", map[string]string{"pod.yaml": "apiVersion: rbac.authorization.k8s.io/v1\n" +
			"kind: RoleBinding\nmetadata: {name: b}\nroleRef: {kind: Role, name: r}\n" +
			"subjects: [{kind: ServiceAccount, name: default, namespace: kube-system}]\n"}, "namespace"},
		{"a file of its own", map[string]string{"other.yaml": pod}, "other.yaml"},
		{"too large", map[string]string{"pod.yaml": big}, "64 KiB"},
		{"the cap's name", map[string]string{"pod.yaml": "apiVersion: v1\nkind: ResourceQuota\n" +
			"metadata: {name: academy-cap}\n"}, "academy-cap"},
		{"a provided object's name", map[string]string{"pod.yaml": "apiVersion: apps/v1\nkind: Deployment\n" +
			"metadata: {name: web}\n"}, "provided"},
		{"only comments", map[string]string{"pod.yaml": "# nothing yet\n"}, "no object in pod.yaml"},
		{"no apiVersion", map[string]string{"pod.yaml": "kind: Pod\nmetadata: {name: p}\n"}, "apiVersion"},
		{"no name", map[string]string{"pod.yaml": "apiVersion: v1\nkind: Pod\nmetadata: {}\n"}, "metadata.name"},
		{"not YAML", map[string]string{"pod.yaml": "kind: [\n"}, "pod.yaml"},
		{"not an object", map[string]string{"pod.yaml": "- a\n- b\n"}, "pod.yaml"},
		// kubectl reads YAML as goyaml.v2 does, where a later merge key overrides kind: never let one through
		{"a merge key", map[string]string{"pod.yaml": "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: a}\n" +
			"<<: {apiVersion: rbac.authorization.k8s.io/v1, kind: ClusterRoleBinding}\n"}, "merge"},
		{"a nested merge key", map[string]string{"pod.yaml": "apiVersion: v1\nkind: ConfigMap\nmetadata:\n" +
			"  name: a\n  <<: {namespace: kube-system}\n"}, "merge"},
		// kubectl applies the items of anything with an items list
		{"a list in disguise", map[string]string{"pod.yaml": "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: a}\n" +
			"items: [{apiVersion: v1, kind: Namespace, metadata: {name: x}}]\n"}, "items"},
		{"a Role on namespaces", map[string]string{"pod.yaml": "apiVersion: rbac.authorization.k8s.io/v1\nkind: Role\n" +
			"metadata: {name: r}\nrules: [{apiGroups: [\"\"], resources: [namespaces], verbs: [patch]}]\n"}, "namespaces"},
		{"a Role on everything", map[string]string{"pod.yaml": "apiVersion: rbac.authorization.k8s.io/v1\nkind: Role\n" +
			"metadata: {name: r}\nrules: [{apiGroups: [\"\"], resources: [\"*\"], verbs: [get]}]\n"}, "*"},
		{"a Role that escalates", map[string]string{"pod.yaml": "apiVersion: rbac.authorization.k8s.io/v1\nkind: Role\n" +
			"metadata: {name: r}\nrules: [{apiGroups: [rbac.authorization.k8s.io], resources: [roles], verbs: [escalate]}]\n"},
			"escalate"},
		{"a reading Role", map[string]string{"pod.yaml": "apiVersion: rbac.authorization.k8s.io/v1\nkind: Role\n" +
			"metadata: {name: r}\nrules: [{apiGroups: [\"\"], resources: [pods], verbs: [get, list]}]\n"}, ""},
		{"external IPs", map[string]string{"svc.yaml": "apiVersion: v1\nkind: Service\nmetadata: {name: s}\n" +
			"spec: {externalIPs: [203.0.113.7], ports: [{port: 80}]}\n"}, "externalIPs"},
		{"a load balancer IP", map[string]string{"svc.yaml": "apiVersion: v1\nkind: Service\nmetadata: {name: s}\n" +
			"spec: {loadBalancerIP: 203.0.113.7}\n"}, "loadBalancerIP"},
		{"the grader's account", map[string]string{"pod.yaml": "apiVersion: v1\nkind: Pod\nmetadata: {name: p}\n" +
			"spec: {serviceAccountName: academy-cap, containers: [{name: c, image: x}]}\n"}, "academy-cap"},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := challenge.Guard(manifestDef(), c.files)
			switch {
			case c.want == "" && err != nil:
				t.Fatalf("refused: %v", err)
			case c.want != "" && (!errors.Is(err, challenge.ErrInvalidManifest) || !strings.Contains(err.Error(), c.want)):
				t.Fatalf("want %q, got %v", c.want, err)
			}
		})
	}
}

func steps(t *testing.T, raws []json.RawMessage) []map[string]any {
	t.Helper()
	out := make([]map[string]any, len(raws))
	for i, r := range raws {
		if err := json.Unmarshal(r, &out[i]); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func TestStepsShape(t *testing.T) {
	d := manifestDef()
	dry := steps(t, challenge.DryRunSteps(d))
	if len(dry) != 2 || dry[0]["name"] != "dry-0" || dry[1]["name"] != "dry-1" ||
		!strings.Contains(dry[1]["run"].(map[string]any)["cmd"].(string),
			"--as=system:serviceaccount:${ns}:academy-cap apply --dry-run=server -f 'svc.yaml'") {
		t.Fatalf("%v", dry)
	}
	apply := steps(t, challenge.ApplySteps(d))
	if len(apply) != 1 || apply[0]["name"] != "apply" ||
		!strings.Contains(apply[0]["run"].(map[string]any)["cmd"].(string),
			"--as=system:serviceaccount:${ns}:academy-cap apply -f 'pod.yaml' -f 'svc.yaml'") {
		t.Fatalf("%v", apply)
	}
	ready := steps(t, challenge.ReadySteps(d))
	if len(ready) != 1 || ready[0]["name"] != "ready" || ready[0]["wait_until"].(map[string]any)["timeout"] != "60s" {
		t.Fatalf("%v", ready)
	}
	diag := steps(t, challenge.DiagnoseSteps())
	if len(diag) != 1 || diag[0]["name"] != "diagnose" {
		t.Fatalf("%v", diag)
	}
	cmds := ""
	for _, s := range steps(t, challenge.CapSteps()) {
		cmds += s["run"].(map[string]any)["cmd"].(string) + "\n"
	}
	for _, want := range []string{"pod-security.kubernetes.io/enforce=baseline", "kind: LimitRange", "kind: ResourceQuota",
		"name: academy-cap", "pods: \"8\"", "limits.memory: 512Mi", "requests.memory: 256Mi", "max:", "memory: 256Mi",
		"cpu: 500m", "limits.cpu:", "ephemeral-storage: 1Gi", "limits.ephemeral-storage:",
		"kind: ServiceAccount", "kind: RoleBinding", "kind: ClusterRole\n  name: admin"} {
		if !strings.Contains(cmds, want) {
			t.Errorf("the cap lacks %q:\n%s", want, cmds)
		}
	}
}

// TestReadyCommand runs the ready step's command against a fake `opsforge kubectl` printing canned listings.
func TestReadyCommand(t *testing.T) {
	cmd := steps(t, challenge.ReadySteps(manifestDef()))[0]["wait_until"].(map[string]any)["cmd"].(string)
	for _, c := range []struct {
		name                string
		workloads, ds, pods string
		ready               bool
	}{
		{"nothing to wait for", "", "", "", true},
		{"rolled out", "3|3|3\n", "", "ReplicaSet|True|Running\nReplicaSet|True|Running\n", true},
		{"a replica not ready", "3|2|3\n", "", "ReplicaSet|True|Running\n", false},
		{"an old revision", "3|3|1\n", "", "ReplicaSet|True|Running\n", false},
		{"scaled to zero", "0||\n", "", "", true},
		{"a bare pod not ready", "", "", "|False|Running\n", false},
		{"a bare pod without conditions yet", "", "", "||Pending\n", false},
		{"a job's pod done", "", "", "Job|False|Succeeded\n", true},
		{"a bare pod done", "", "", "|False|Succeeded\n", true},
		{"a bare pod failed", "", "", "|False|Failed\n", false},
		{"a daemonset short", "", "3|2\n", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := t.TempDir()
			fake := "#!/bin/sh\ncase \"$*\" in\n" +
				"*daemonset*) printf '%s' \"$DS\" ;;\n*pods*) printf '%s' \"$PODS\" ;;\n*) printf '%s' \"$WL\" ;;\nesac\n"
			if err := os.WriteFile(filepath.Join(bin, "opsforge"), []byte(fake), 0o700); err != nil { //nolint:gosec // a test script
				t.Fatal(err)
			}
			sh := exec.Command("bash", "-c", cmd) //nolint:gosec // the step under test
			sh.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "WL="+c.workloads, "DS="+c.ds,
				"PODS="+c.pods)
			err := sh.Run()
			if (err == nil) != c.ready {
				t.Fatalf("ready = %v, want %v", err == nil, c.ready)
			}
		})
	}
}

func TestJudgeDryRun(t *testing.T) {
	d := manifestDef()
	bad := lab.RunResult{Metrics: map[string]float64{"dry-0.exit": 0, "dry-1.exit": 1},
		Outputs: map[string]string{"dry-0": "pod/web created (server dry run)\n",
			"dry-1": "error: unknown field \"spec.contaner\"\n"}}
	res := challenge.JudgeDryRun(d, bad)
	if res.Verdict != challenge.InvalidManifest || res.Passed != 1 || res.Total != 2 || len(res.Files) != 2 ||
		!res.Files[0].OK || res.Files[1].OK || !strings.Contains(res.Files[1].Output, "contaner") ||
		res.Files[1].Name != "svc.yaml" || res.Cases == nil {
		t.Fatalf("%+v", res)
	}
	ok := lab.RunResult{Metrics: map[string]float64{"dry-0.exit": 0, "dry-1.exit": 0}}
	if res := challenge.JudgeDryRun(d, ok); res.Verdict != challenge.Accepted || res.Passed != 2 {
		t.Fatalf("%+v", res)
	}
	if res := challenge.JudgeDryRun(d, lab.RunResult{Error: "the lab went down"}); res.Verdict != challenge.Error ||
		res.Error != "the lab went down" {
		t.Fatalf("%+v", res)
	}
}

func statuses(r challenge.Result) []string {
	var out []string
	for _, t := range r.Tests {
		out = append(out, t.Status)
	}
	return out
}

func TestJudgeSubmit(t *testing.T) {
	d := manifestDef()
	applied := lab.RunResult{Metrics: map[string]float64{"apply.exit": 0}}
	ready := &lab.RunResult{Metrics: map[string]float64{"ready.ok": 1}}
	passed := lab.ProbeResult{Passed: true}
	got := 2.0
	failed := lab.ProbeResult{Results: []lab.Expectation{{Metric: "y.exit", Want: "== 0", Got: &got, Checked: true}}}

	res := challenge.JudgeSubmit(d, challenge.SubmitRun{Apply: lab.RunResult{Metrics: map[string]float64{"apply.exit": 1},
		Outputs: map[string]string{"apply": "error: no matches for kind \"Pdo\"\n"}}})
	if res.Verdict != challenge.InvalidManifest || !strings.Contains(res.Output, "Pdo") ||
		!slices.Equal(statuses(res), []string{"not_run", "not_run"}) {
		t.Fatalf("apply failed: %+v", res)
	}

	res = challenge.JudgeSubmit(d, challenge.SubmitRun{Apply: applied,
		Ready: &lab.RunResult{Metrics: map[string]float64{"ready.ok": 0}}, Diagnose: "web 0/1 ImagePullBackOff"})
	if res.Verdict != challenge.TimeLimitExceeded || res.Output != "web 0/1 ImagePullBackOff" ||
		!strings.Contains(res.Error, "60 s") || !slices.Equal(statuses(res), []string{"not_run", "not_run"}) {
		t.Fatalf("not ready: %+v", res)
	}

	res = challenge.JudgeSubmit(d, challenge.SubmitRun{Apply: applied, Ready: ready,
		Probes: []lab.ProbeResult{passed, failed}})
	if res.Verdict != challenge.WrongAnswer || res.Passed != 1 || res.Total != 2 ||
		!slices.Equal(statuses(res), []string{"passed", "failed"}) || len(res.Tests[1].Expectations) != 1 ||
		len(res.Tests[0].Expectations) != 0 {
		t.Fatalf("wrong answer: %+v", res)
	}

	res = challenge.JudgeSubmit(d, challenge.SubmitRun{Apply: applied, Ready: ready,
		Probes: []lab.ProbeResult{passed, passed}})
	if res.Verdict != challenge.Accepted || res.Passed != 2 || res.Total != 2 {
		t.Fatalf("accepted: %+v", res)
	}

	res = challenge.JudgeSubmit(d, challenge.SubmitRun{Apply: applied, Ready: ready,
		Probes: []lab.ProbeResult{passed, {Error: "probe job lost"}}})
	if res.Verdict != challenge.Error || res.Error != "probe job lost" {
		t.Fatalf("a probe that could not run: %+v", res)
	}

	res = challenge.JudgeSubmit(d, challenge.SubmitRun{Failure: "the lab is busy"})
	if res.Verdict != challenge.Error || res.Error != "the lab is busy" {
		t.Fatalf("failure: %+v", res)
	}
}
