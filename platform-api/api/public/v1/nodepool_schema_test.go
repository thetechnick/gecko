package v1

import (
	"context"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestNodePoolSchemaChannelGroup(t *testing.T) {
	processor := newSchemaProcessor(t, NodePoolSchemaYAML)
	for _, group := range []string{"stable", "fast", "candidate", "eus", "nightly", "dev-preview", "a", strings.Repeat("a", 63)} {
		t.Run("accept-"+group, func(t *testing.T) {
			if errs := processor.Process(context.Background(), nodePoolAsMap(t, group), nil); len(errs) > 0 {
				t.Fatalf("expected channelGroup %q to pass schema validation, got: %v", group, errs)
			}
		})
	}
	for _, group := range []string{"", "Nightly", "-nightly", "nightly-", "nightly_x", "nightly.4", strings.Repeat("a", 64)} {
		t.Run("reject-"+group, func(t *testing.T) {
			errs := processor.Process(context.Background(), nodePoolAsMap(t, group), nil)
			if len(errs) == 0 || !strings.Contains(errs.ToAggregate().Error(), "channelGroup") {
				t.Fatalf("expected channelGroup %q to fail schema validation, got: %v", group, errs)
			}
		})
	}
}

func TestNodePoolSchemaReleaseVersion(t *testing.T) {
	processor := newSchemaProcessor(t, NodePoolSchemaYAML)
	for _, tt := range []struct {
		version string
		valid   bool
	}{
		{version: "4.23.9", valid: true},
		{version: "5.0.0-ec.6", valid: true},
		{version: "4.23"},
		{version: "5.0"},
		{version: "", valid: true},
		{version: "04.23"},
		{version: "4.023"},
		{version: "4.23-rc.1"},
		{version: "4"},
		{version: "v4.23.9"},
		{version: "4.23.9-01"},
	} {
		t.Run(tt.version, func(t *testing.T) {
			for _, operation := range []string{"create", "update"} {
				t.Run(operation, func(t *testing.T) {
					object := nodePoolAsMap(t, "stable")
					object["spec"].(map[string]any)["release"].(map[string]any)["version"] = tt.version
					var old map[string]any
					if operation == "update" {
						old = nodePoolAsMap(t, "stable")
					}
					errs := processor.Process(t.Context(), object, old)
					if tt.valid && len(errs) > 0 {
						t.Fatalf("expected version %q to pass schema validation, got: %v", tt.version, errs)
					}
					if !tt.valid && (len(errs) == 0 || !strings.Contains(errs.ToAggregate().Error(), "version must be")) {
						t.Fatalf("expected version %q to fail version validation, got: %v", tt.version, errs)
					}
				})
			}
		})
	}
}

func TestNodePoolSchemaOmittedVersion(t *testing.T) {
	processor := newSchemaProcessor(t, NodePoolSchemaYAML)
	object := nodePoolAsMap(t, "stable")
	delete(object["spec"].(map[string]any)["release"].(map[string]any), "version")
	if errs := processor.Process(t.Context(), object, nil); len(errs) > 0 {
		t.Fatalf("omitted version must allow inheritance from the Cluster: %v", errs)
	}
}

func TestNodePoolSchemaNetworkTags(t *testing.T) {
	processor := newSchemaProcessor(t, NodePoolSchemaYAML)
	withTag := func(tag string) map[string]any {
		object := nodePoolAsMap(t, "stable")
		gcp := object["spec"].(map[string]any)["platform"].(map[string]any)["gcp"].(map[string]any)
		gcp["networkTags"] = []any{tag}
		return object
	}
	for _, tag := range []string{"web", "web-tier", "a", "tier1", strings.Repeat("a", 63)} {
		t.Run("accept-"+tag, func(t *testing.T) {
			if errs := processor.Process(t.Context(), withTag(tag), nil); len(errs) > 0 {
				t.Fatalf("expected networkTag %q to pass schema validation, got: %v", tag, errs)
			}
		})
	}
	for _, tag := range []string{"", "Web", "1web", "web-", "web_tier", "web tier", strings.Repeat("a", 64)} {
		t.Run("reject-"+tag, func(t *testing.T) {
			if errs := processor.Process(t.Context(), withTag(tag), nil); len(errs) == 0 {
				t.Fatalf("expected networkTag %q to fail schema validation", tag)
			}
		})
	}
}

func TestNodePoolSchemaResourceLabels(t *testing.T) {
	processor := newSchemaProcessor(t, NodePoolSchemaYAML)
	withLabel := func(key, value string) map[string]any {
		object := nodePoolAsMap(t, "stable")
		gcp := object["spec"].(map[string]any)["platform"].(map[string]any)["gcp"].(map[string]any)
		gcp["resourceLabels"] = []any{map[string]any{"key": key, "value": value}}
		return object
	}
	for _, label := range [][2]string{{"env", "prod"}, {"env", ""}, {"goog-partner-solution", "partner"}} {
		if errs := processor.Process(t.Context(), withLabel(label[0], label[1]), nil); len(errs) > 0 {
			t.Fatalf("expected label %q=%q to pass schema validation, got: %v", label[0], label[1], errs)
		}
	}
	for _, label := range [][2]string{{"Env", "prod"}, {"goog-foo", "x"}, {"env", "Prod"}, {"env-", "x"}} {
		if errs := processor.Process(t.Context(), withLabel(label[0], label[1]), nil); len(errs) == 0 {
			t.Fatalf("expected label %q=%q to fail schema validation", label[0], label[1])
		}
	}
}

func nodePoolAsMap(t *testing.T, group string) map[string]any {
	t.Helper()
	return objectAsMap(t, NodePool{
		TypeMeta:   metav1.TypeMeta{APIVersion: GroupVersion.String(), Kind: "NodePool"},
		ObjectMeta: metav1.ObjectMeta{Name: "test-nodepool", Namespace: "test-namespace"},
		Spec: NodePoolSpec{
			ClusterID: "test-cluster",
			Platform: NodePoolPlatformSpec{
				Type: "GCP",
				GCP:  &GCPNodePoolPlatform{MachineType: "n2-standard-4", Zone: "us-central1-a", Subnet: "test-subnet"},
			},
			Release: NodePoolReleaseSpec{Version: "5.0.0-ec.6", ChannelGroup: group},
		},
	})
}
