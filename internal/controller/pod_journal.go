package controller

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/validation"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const compressedJournalPrefix = "gzip:"
const maxDecodedJournalBytes = 8 << 20

func decodePodJournal(value string) ([]observedPod, error) {
	if value == "" {
		return nil, nil
	}
	data := []byte(value)
	if encoded, ok := strings.CutPrefix(value, compressedJournalPrefix); ok {
		reader, err := gzip.NewReader(base64.NewDecoder(base64.StdEncoding, strings.NewReader(encoded)))
		if err != nil {
			return nil, err
		}
		data, err = io.ReadAll(io.LimitReader(reader, maxDecodedJournalBytes+1))
		closeErr := reader.Close()
		if closeErr != nil {
			return nil, closeErr
		}
		if err != nil {
			return nil, err
		}
	}
	if len(data) > maxDecodedJournalBytes {
		return nil, fmt.Errorf("decoded pod journal exceeds %d bytes", maxDecodedJournalBytes)
	}
	var pods []observedPod
	if err := json.Unmarshal(data, &pods); err != nil {
		return nil, err
	}
	return pods, nil
}

func encodePodJournal(pods []observedPod, annotations map[string]string) (string, error) {
	data, err := json.Marshal(pods)
	if err != nil {
		return "", err
	}
	if len(data) > maxDecodedJournalBytes {
		return "", fmt.Errorf("decoded pod journal exceeds %d bytes", maxDecodedJournalBytes)
	}
	budget := validation.TotalAnnotationSizeLimitB - len(metricsPodsAnnotation)
	for k, v := range annotations {
		if k != metricsPodsAnnotation {
			budget -= len(k) + len(v)
		}
	}
	if len(data) <= budget && len(data) <= validation.TotalAnnotationSizeLimitB/2 {
		return string(data), nil
	}
	value, err := compressPodJournal(data)
	if err != nil {
		return "", err
	}
	// UID order scatters adjacent start and end times across gzip windows.
	// Near the annotation limit, try grouping contemporaneous Pods without
	// changing the order used by metric sampling or dropping any history.
	if len(value) > budget*3/4 && len(pods) > 1 {
		ordered := slices.Clone(pods)
		slices.SortStableFunc(ordered, func(a, b observedPod) int {
			return a.Created.Compare(b.Created)
		})
		data, err = json.Marshal(ordered)
		if err != nil {
			return "", err
		}
		grouped, err := compressPodJournal(data)
		if err != nil {
			return "", err
		}
		if len(grouped) < len(value) {
			value = grouped
		}
	}
	if len(value) > budget {
		return "", fmt.Errorf("complete pod history needs %d annotation bytes, %d available", len(value), budget)
	}
	return value, nil
}

func compressPodJournal(data []byte) (string, error) {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(data); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	return compressedJournalPrefix + base64.StdEncoding.EncodeToString(compressed.Bytes()), nil
}

// Compare only the prior journal when it exists. Status and unrelated
// annotation updates are independent of this merge. The initial insertion
// uses resourceVersion because JSON Patch cannot test for an absent key.
func podHistoryPatch(obj client.Object, value string) client.Patch {
	old, exists := obj.GetAnnotations()[metricsPodsAnnotation]
	if !exists {
		data, _ := json.Marshal(map[string]any{"metadata": map[string]any{"uid": obj.GetUID(), "resourceVersion": obj.GetResourceVersion(), "annotations": map[string]string{metricsPodsAnnotation: value}}})
		return client.RawPatch(types.MergePatchType, data)
	}
	path := "/metadata/annotations/optipod.io~1metrics-pods"
	type operation struct {
		Op    string `json:"op"`
		Path  string `json:"path"`
		Value string `json:"value"`
	}
	data, _ := json.Marshal([]operation{{"test", "/metadata/uid", string(obj.GetUID())}, {"test", path, old}, {"replace", path, value}})
	return client.RawPatch(types.JSONPatchType, data)
}
