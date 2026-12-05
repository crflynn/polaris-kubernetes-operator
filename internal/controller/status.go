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
	"encoding/json"
	"fmt"
	"reflect"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func patchStatus(ctx context.Context, c client.Client, object client.Object) error {
	objectValue := reflect.ValueOf(object)
	if objectValue.Kind() != reflect.Pointer || objectValue.IsNil() {
		return fmt.Errorf("object %T has no serialized status", object)
	}
	status := objectValue.Elem().FieldByName("Status")
	if !status.IsValid() || !status.CanInterface() {
		return fmt.Errorf("object %T has no serialized status", object)
	}

	encodedStatus, err := json.Marshal(status.Interface())
	if err != nil {
		return fmt.Errorf("marshal status for %T: %w", object, err)
	}
	if len(encodedStatus) == 0 {
		return fmt.Errorf("object %T has no serialized status", object)
	}

	patch := make([]byte, 0, len(encodedStatus)+64)
	patch = append(patch, `[{"op":"add","path":"/status","value":`...)
	patch = append(patch, encodedStatus...)
	patch = append(patch, `}]`...)
	return c.Status().Patch(ctx, object, client.RawPatch(types.JSONPatchType, patch))

}
