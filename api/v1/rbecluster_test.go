package v1

import (
	"encoding/json"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestWorkerImagePullSecretRoundTripAndDeepCopy(t *testing.T) {
	original := &RbeCluster{
		Spec: RbeClusterSpec{
			Worker: RbeWorkerSpec{
				ImagePullSecrets: []corev1.LocalObjectReference{
					{Name: "registry-pull"},
					{Name: "secondary-registry"},
				},
			},
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded RbeCluster
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Spec.Worker.ImagePullSecrets) != 2 ||
		decoded.Spec.Worker.ImagePullSecrets[1].Name != "secondary-registry" {
		t.Fatalf("registry references did not survive serialization: %s", data)
	}
	copied := decoded.DeepCopy()
	copied.Spec.Worker.ImagePullSecrets[0].Name = "other-registry"
	if decoded.Spec.Worker.ImagePullSecrets[0].Name != "registry-pull" {
		t.Fatal("DeepCopy aliases registry references in the informer object")
	}
}
