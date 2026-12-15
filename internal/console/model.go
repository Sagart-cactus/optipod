// Package console implements the persistent, read-only multi-cluster console.
package console

import (
	"encoding/json"
	"time"

	"github.com/optipod/optipod/internal/consoleprotocol"
)

const ProtocolVersion = consoleprotocol.ProtocolVersion

const resourcePolicies = "policies"
const resourceWorkloads = "workloads"

type Batch = consoleprotocol.Batch
type Policy = consoleprotocol.Policy

func Digest(value any) string {
	return consoleprotocol.Digest(value)
}

type Cluster struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	UID          string     `json:"uid"`
	LastSequence int64      `json:"lastSequence"`
	CapturedAt   *time.Time `json:"capturedAt"`
	ReceivedAt   *time.Time `json:"receivedAt"`
	Warnings     []string   `json:"warnings"`
}

type Query struct {
	NamespaceScopes                               map[string][]string
	Namespaces                                    []string
	Clusters                                      []string
	Cluster, Namespace, UID, Search, Mode, Cursor string
	Limit                                         int
	IncludeDeleted                                bool
}

type Item struct {
	ID         int64           `json:"id"`
	ClusterID  string          `json:"clusterID"`
	ObservedAt time.Time       `json:"observedAt"`
	Deleted    bool            `json:"deleted"`
	Data       json.RawMessage `json:"data"`
}

type Page struct {
	Items      []Item `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}
