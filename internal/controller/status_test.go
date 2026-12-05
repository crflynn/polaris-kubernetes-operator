/*
Copyright 2026 Polaris Kubernetes Operator contributors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"testing"
	"time"

	polarisv1alpha1 "github.com/apache/polaris-kubernetes-operator/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestPatchStatusPreservesConcurrentMetadataUpdate(t *testing.T) {
	ctx := context.Background()
	scheme := runtime.NewScheme()
	if err := polarisv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	connection := &polarisv1alpha1.PolarisConnection{
		ObjectMeta: metav1.ObjectMeta{Namespace: "test", Name: "connection"},
	}
	kubeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&polarisv1alpha1.PolarisConnection{}).
		WithObjects(connection).
		Build()

	stale := connection.DeepCopy()
	checkedAt := metav1.NewTime(time.Date(2026, time.December, 4, 12, 0, 0, 0, time.UTC))
	stale.Status.LastCheckedTime = &checkedAt

	latest := &polarisv1alpha1.PolarisConnection{}
	key := types.NamespacedName{Namespace: connection.Namespace, Name: connection.Name}
	if err := kubeClient.Get(ctx, key, latest); err != nil {
		t.Fatal(err)
	}
	latest.Annotations = map[string]string{"updated-concurrently": "true"}
	if err := kubeClient.Update(ctx, latest); err != nil {
		t.Fatal(err)
	}

	if err := patchStatus(ctx, kubeClient, stale); err != nil {
		t.Fatalf("patch status after metadata update: %v", err)
	}

	got := &polarisv1alpha1.PolarisConnection{}
	if err := kubeClient.Get(ctx, key, got); err != nil {
		t.Fatal(err)
	}
	if got.Annotations["updated-concurrently"] != "true" {
		t.Fatalf("concurrent metadata update was lost: %#v", got.Annotations)
	}
	if got.Status.LastCheckedTime == nil || !got.Status.LastCheckedTime.Equal(&checkedAt) {
		t.Fatalf("status patch did not persist LastCheckedTime: %#v", got.Status.LastCheckedTime)
	}
}
