package consoleagent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/optipod/optipod/internal/consoleprotocol"
)

func TestReplayV1QueueAcrossProtocolExtraction(t *testing.T) {
	// Captured from v1.6.4. The server uses the digest to detect duplicate deliveries.
	const state = `{"binding":"binding","stream":"stream","sequence":41,"seen":{}}`
	const pending = `{"version":1,"clusterUID":"test-uid","streamID":"stream","sequence":42,"capturedAt":"2026-01-02T03:04:05Z","runID":"r1","complete":true,` +
		`"policies":[{"uid":"u1","namespace":"default","name":"example","generation":1,"spec":{"mode":"","selector":{},` +
		`"metricsConfig":{"startupIgnore":"0s","maxSampleAge":"0s","minimumHistory":"0s","provider":"","rollingWindow":"0s"},` +
		`"resourceBounds":{"cpu":{"min":"0","max":"0"},"memory":{"min":"0","max":"0"}},` +
		`"updateStrategy":{"recommendationTTL":"0s","allowInPlaceResize":false,"allowRecreate":false},"reconciliationInterval":"0s"}}],"warnings":["example warning"]}`
	expected := sha256.Sum256([]byte(pending))
	digest := hex.EncodeToString(expected[:])
	dir := t.TempDir()
	path := filepath.Join(dir, "batch-00000000000000000042.json")
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte(state), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(pending), 0600); err != nil {
		t.Fatal(err)
	}
	q, err := OpenQueue(dir, "binding", 8*1024*1024)
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	batch, err := readBatch(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := batch.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := consoleprotocol.Digest(batch); got != digest {
		t.Fatalf("replayed batch digest = %s, want %s", got, digest)
	}
	next := queueBatch()
	if err := q.Enqueue(next); err != nil {
		t.Fatal(err)
	}
	if next.Version != 1 || next.StreamID != "stream" || next.Sequence != 43 {
		t.Fatalf("lost v1 stream position after restart: %+v", next)
	}
}

func TestV1AgentHealthJSON(t *testing.T) {
	last := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	data, err := json.Marshal(consoleprotocol.AgentHealth{
		Version: "0.3.1", KubernetesVersion: "v1.35", QueueBytes: 512,
		QueueLimit: consoleprotocol.MaxBatchBytes, LastUpload: &last,
	})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"version":"0.3.1","kubernetesVersion":"v1.35","queueBytes":512,"queueLimit":8388608,"lastUpload":"2026-01-02T03:04:05Z"}`
	if string(data) != want {
		t.Fatalf("heartbeat = %s, want %s", data, want)
	}
}
