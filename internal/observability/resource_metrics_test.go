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

package observability

import (
	"context"
	"testing"

	polarisv1alpha1 "github.com/apache/polaris-kubernetes-operator/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

const resourceMetricsTestNamespace = "test"

func TestCountResourceKindCountsObjectsWithoutReadyConditionAsUnready(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := polarisv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		&polarisv1alpha1.PolarisCatalog{
			ObjectMeta: metav1.ObjectMeta{Name: "ready", Namespace: resourceMetricsTestNamespace},
			Status: polarisv1alpha1.PolarisCatalogStatus{Conditions: []metav1.Condition{{
				Type: "Ready", Status: metav1.ConditionTrue,
			}}},
		},
		&polarisv1alpha1.PolarisCatalog{
			ObjectMeta: metav1.ObjectMeta{Name: "not-ready", Namespace: resourceMetricsTestNamespace},
			Status: polarisv1alpha1.PolarisCatalogStatus{Conditions: []metav1.Condition{{
				Type: "Ready", Status: metav1.ConditionFalse,
			}}},
		},
		&polarisv1alpha1.PolarisCatalog{
			ObjectMeta: metav1.ObjectMeta{Name: "pending", Namespace: resourceMetricsTestNamespace},
		},
	).Build()
	list := &polarisv1alpha1.PolarisCatalogList{}

	got, err := countResourceKind(
		context.Background(),
		reader,
		"PolarisCatalog",
		list,
		func() []polarisv1alpha1.PolarisCatalog { return list.Items },
		func(resource *polarisv1alpha1.PolarisCatalog) []metav1.Condition { return resource.Status.Conditions },
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.total != 3 || got.unready != 2 {
		t.Fatalf("countResourceKind() = total %d, unready %d; want 3, 2", got.total, got.unready)
	}
}
