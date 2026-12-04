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
	"reflect"

	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

func primaryResourceFilter() builder.ForOption {
	return builder.WithPredicates(primaryResourcePredicate())
}

func primaryResourcePredicate() predicate.Predicate {
	return predicate.Funcs{
		CreateFunc:  func(event.CreateEvent) bool { return true },
		DeleteFunc:  func(event.DeleteEvent) bool { return true },
		GenericFunc: func(event.GenericEvent) bool { return true },
		UpdateFunc: func(update event.UpdateEvent) bool {
			oldObject, oldOK := update.ObjectOld.(client.Object)
			newObject, newOK := update.ObjectNew.(client.Object)
			if !oldOK || !newOK {
				return true
			}

			return oldObject.GetGeneration() != newObject.GetGeneration() ||
				!reflect.DeepEqual(oldObject.GetLabels(), newObject.GetLabels()) ||
				!reflect.DeepEqual(oldObject.GetAnnotations(), newObject.GetAnnotations()) ||
				!reflect.DeepEqual(oldObject.GetOwnerReferences(), newObject.GetOwnerReferences()) ||
				!reflect.DeepEqual(oldObject.GetFinalizers(), newObject.GetFinalizers()) ||
				!reflect.DeepEqual(oldObject.GetDeletionTimestamp(), newObject.GetDeletionTimestamp())
		},
	}
}
