// Command opsforge-fake serves the fake OpsForge API (internal/opsforgeapi/opsforgefake) for the e2e suite: an
// empty lab, every step valid, workspaces in memory, an echoing terminal, and a manifest challenge judge (judge). It writes its token to -token-file and,
// with -url-file, its URL once it listens (-addr 127.0.0.1:0 picks a free port).
//
//	opsforge-fake -addr 127.0.0.1:18092 -token-file /tmp/token [-url-file /tmp/url]
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/IhebBelhadj/opsforge-academy/academy/internal/opsforgeapi/opsforgefake"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18092", "listen address")
	tokenFile := flag.String("token-file", "", "where to write the token (required)")
	urlFile := flag.String("url-file", "", "where to write the URL once listening (optional)")
	flag.Parse()
	if *tokenFile == "" {
		fmt.Fprintln(os.Stderr, "opsforge-fake: -token-file is required")
		os.Exit(2)
	}
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	token := hex.EncodeToString(b)
	if err := os.WriteFile(*tokenFile, []byte(token+"\n"), 0o600); err != nil {
		log.Fatal(err)
	}
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	if *urlFile != "" {
		if err := os.WriteFile(*urlFile, []byte("http://"+ln.Addr().String()+"\n"), 0o600); err != nil {
			log.Fatal(err)
		}
	}
	fake := opsforgefake.New(token)
	fake.Action = judge(fake)
	srv := &http.Server{Handler: fake, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.Serve(ln))
}

// judge answers a manifest challenge's actions as kubectl and the cluster would for the e2e suite: a sandbox file
// holding FAIL makes the dry runs and the apply exit 1 ("error: FAIL in manifest"), anything else is applied and
// ready at once (the tests' probes pass: the fake's default). Other actions ran with nothing measured.
func judge(fake *opsforgefake.Fake) func(string, json.RawMessage) (any, error) {
	return func(sandbox string, in json.RawMessage) (any, error) {
		var doc struct {
			Steps []struct {
				Name string `json:"name"`
			} `json:"steps"`
		}
		if err := json.Unmarshal(in, &doc); err != nil {
			return nil, err
		}
		failing := false
		if files, err := fake.Files.List(context.Background(), sandbox); err == nil {
			for _, f := range files {
				data, _ := fake.Files.Read(context.Background(), sandbox, f.Path)
				failing = failing || strings.Contains(string(data), "FAIL")
			}
		}
		metrics, outputs := map[string]float64{}, map[string]string{}
		for _, st := range doc.Steps {
			switch {
			case strings.HasPrefix(st.Name, "dry-") || st.Name == "apply":
				metrics[st.Name+".exit"], outputs[st.Name] = 0, st.Name+": configured"
				if failing {
					metrics[st.Name+".exit"], outputs[st.Name] = 1, "error: FAIL in manifest"
				}
			case st.Name == "ready":
				metrics["ready.ok"], metrics["ready.seconds"] = 1, 1
			}
		}
		return map[string]any{"contract": 1, "metrics": metrics, "outputs": outputs, "log": []string{},
			"error": nil}, nil
	}
}
