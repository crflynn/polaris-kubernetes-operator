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
	"testing"
	"time"

	polarisv1alpha1 "github.com/apache/polaris-kubernetes-operator/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

func TestPrimaryResourcePredicate(t *testing.T) {
	base := &polarisv1alpha1.PolarisConnection{
		ObjectMeta: metav1.ObjectMeta{
			Namespace:       "polaris-e2e",
			Name:            testPolarisName,
			Generation:      1,
			ResourceVersion: "1",
		},
		Spec: polarisv1alpha1.PolarisConnectionSpec{
			ManagementURL: "https://polaris.example",
		},
	}

	deletionTime := metav1.NewTime(time.Date(2026, time.December, 4, 12, 0, 0, 0, time.UTC))
	tests := []struct {
		name   string
		mutate func(*polarisv1alpha1.PolarisConnection)
		want   bool
	}{
		{
			name: "status-only update",
			mutate: func(object *polarisv1alpha1.PolarisConnection) {
				object.ResourceVersion = "2"
				object.Status.ManagementURL = "https://polaris.example"
				object.Status.LastCheckedTime = &deletionTime
			},
			want: false,
		},
		{
			name: "spec update",
			mutate: func(object *polarisv1alpha1.PolarisConnection) {
				object.Spec.ManagementURL = "https://new-polaris.example"
				object.Generation = 2
			},
			want: true,
		},
		{
			name: "label update",
			mutate: func(object *polarisv1alpha1.PolarisConnection) {
				object.Labels = map[string]string{namespaceTestOwnerValue: testAnalyticsOwner}
			},
			want: true,
		},
		{
			name: "annotation update",
			mutate: func(object *polarisv1alpha1.PolarisConnection) {
				object.Annotations = map[string]string{"owner": "operator"}
			},
			want: true,
		},
		{
			name: "owner reference update",
			mutate: func(object *polarisv1alpha1.PolarisConnection) {
				object.OwnerReferences = []metav1.OwnerReference{{APIVersion: "v1", Kind: "ConfigMap", Name: "owner", UID: types.UID("owner")}}
			},
			want: true,
		},
		{
			name: "finalizer update",
			mutate: func(object *polarisv1alpha1.PolarisConnection) {
				object.Finalizers = []string{"polaris.apache.org/finalizer"}
			},
			want: true,
		},
		{
			name: "deletion timestamp update",
			mutate: func(object *polarisv1alpha1.PolarisConnection) {
				object.DeletionTimestamp = &deletionTime
			},
			want: true,
		},
	}

	predicate := primaryResourcePredicate()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			updated := base.DeepCopy()
			test.mutate(updated)
			if got := predicate.Update(event.UpdateEvent{ObjectOld: base, ObjectNew: updated}); got != test.want {
				t.Fatalf("Update() = %t, want %t", got, test.want)
			}
		})
	}

	if !predicate.Create(event.CreateEvent{Object: base}) {
		t.Fatal("Create() filtered a create event")
	}
	if !predicate.Delete(event.DeleteEvent{Object: base}) {
		t.Fatal("Delete() filtered a delete event")
	}
	if !predicate.Generic(event.GenericEvent{Object: base}) {
		t.Fatal("Generic() filtered a generic event")
	}
}
