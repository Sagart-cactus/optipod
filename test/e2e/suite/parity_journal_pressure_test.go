package suite

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/webhook"
	"github.com/optipod/optipod/test/e2e/framework"
	"k8s.io/apimachinery/pkg/api/validation"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

var _ = Describe("Pod history near the annotation limit", Label("parity", "metrics-lifecycle", "journal-pressure"), func() {
	It("publishes a webhook plan while retaining retired Pod identities", func(ctx context.Context) {
		ns := specNamespace(ctx, "journal")
		DeferCleanup(func(ctx context.Context) { Expect(framework.DeleteNamespace(ctx, env.Clients, ns.Name)).To(Succeed()) })
		samples := smokeSamples()[:1]
		dep := createSmokeWorkload(ctx, ns.Name, "journal", samples)
		registerContainerSeries(ctx, ns.Name, dep, samples)

		// Seed a legacy gzip journal with creation times outside the sampling
		// window and inside retention. UID order mixes unrelated generations.
		const count = 6007
		type record struct {
			Name    string    `json:"name"`
			UID     string    `json:"uid"`
			Created time.Time `json:"created"`
			Ended   time.Time `json:"ended"`
		}
		ids := rand.New(rand.NewPCG(1, 2)).Perm(count)
		start := time.Now().UTC().Add(-20 * 24 * time.Hour).Truncate(time.Hour)
		history := make([]record, count)
		for i := range history {
			t := start.Add(time.Duration(i) * time.Minute)
			history[i] = record{fmt.Sprintf("pod-%05d", i), fmt.Sprintf("uid-%05d", ids[i]), t, t.Add(time.Hour)}
		}
		var buf bytes.Buffer
		writer := gzip.NewWriter(&buf)
		Expect(json.NewEncoder(writer).Encode(history)).To(Succeed())
		Expect(writer.Close()).To(Succeed())
		const key = "optipod.io/metrics-pods"
		value := "gzip:" + base64.StdEncoding.EncodeToString(buf.Bytes())
		// Leave room for the live Pod and plan but not the scattered UID encoding.
		padding := strings.Repeat("x", validation.TotalAnnotationSizeLimitB-len(value)-8192)
		annotations := map[string]string{key: value, "example.org/padding": padding}
		patch, err := json.Marshal(map[string]any{"metadata": map[string]any{"annotations": annotations}})
		Expect(err).NotTo(HaveOccurred())
		_, err = env.Clients.Kube.AppsV1().Deployments(ns.Name).Patch(ctx, dep.Name, types.MergePatchType, patch, metav1.PatchOptions{})
		Expect(err).NotTo(HaveOccurred())

		p := framework.NewPolicyFixture(ns.Name, "journal", api.ModeAuto, framework.WithReconciliationInterval(time.Second))
		Expect(env.Clients.Ctrl.Create(ctx, p)).To(Succeed())
		got := waitForDeploymentAnnotation(ctx, ns.Name, dep.Name, webhookApplyAnnotations(samples))
		expiry, err := time.Parse(time.RFC3339Nano, got.Annotations[webhook.RecommendationExpiry])
		Expect(err).NotTo(HaveOccurred())
		Expect(expiry).To(BeTemporally(">", time.Now()))
		Expect(got.Annotations["example.org/padding"]).To(Equal(padding))
		input := strings.TrimPrefix(got.Annotations[key], "gzip:")
		reader, err := gzip.NewReader(base64.NewDecoder(base64.StdEncoding, strings.NewReader(input)))
		Expect(err).NotTo(HaveOccurred())
		var records []record
		Expect(json.NewDecoder(reader).Decode(&records)).To(Succeed())
		Expect(reader.Close()).To(Succeed())
		Expect(records).To(HaveLen(count + 1))
		for i, r := range records[:count] {
			Expect(r).To(Equal(history[i]))
		}
	})
})
