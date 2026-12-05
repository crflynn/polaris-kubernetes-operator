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
	"fmt"
	"time"

	polarisv1alpha1 "github.com/apache/polaris-kubernetes-operator/api/v1alpha1"
	"github.com/go-logr/logr"
	"github.com/prometheus/client_golang/prometheus"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	controllerMetrics "sigs.k8s.io/controller-runtime/pkg/metrics"
)

const resourceMetricsInterval = 30 * time.Second

var resourceKinds = [...]string{
	"PolarisCatalog",
	"PolarisCatalogRole",
	"PolarisCatalogRoleBinding",
	"PolarisCatalogRoleGrant",
	"PolarisConnection",
	"PolarisGenericTable",
	"PolarisNamespace",
	"PolarisPolicy",
	"PolarisPolicyBinding",
	"PolarisPrincipal",
	"PolarisPrincipalRole",
	"PolarisPrincipalRoleBinding",
	"PolarisTable",
	"PolarisView",
}

// ResourceMetrics publishes Polaris resource counts from the operator's cache.
type ResourceMetrics struct {
	reader           client.Reader
	logger           logr.Logger
	managedResources *prometheus.GaugeVec
	unreadyResources *prometheus.GaugeVec
}

// NewResourceMetrics registers resource count metrics and returns their updater.
func NewResourceMetrics(reader client.Reader, logger logr.Logger) (*ResourceMetrics, error) {
	managedResources := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "polaris_operator_managed_resources",
		Help: "Number of Polaris custom resources visible to this operator, by resource kind.",
	}, []string{"resource_kind"})
	unreadyResources := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "polaris_operator_unready_resources",
		Help: "Number of Polaris custom resources without a True Ready condition, by resource kind.",
	}, []string{"resource_kind"})

	if err := controllerMetrics.Registry.Register(managedResources); err != nil {
		return nil, fmt.Errorf("register managed resource metrics: %w", err)
	}
	if err := controllerMetrics.Registry.Register(unreadyResources); err != nil {
		controllerMetrics.Registry.Unregister(managedResources)
		return nil, fmt.Errorf("register unready resource metrics: %w", err)
	}

	for _, kind := range resourceKinds {
		managedResources.WithLabelValues(kind).Set(0)
		unreadyResources.WithLabelValues(kind).Set(0)
	}

	return &ResourceMetrics{
		reader:           reader,
		logger:           logger,
		managedResources: managedResources,
		unreadyResources: unreadyResources,
	}, nil
}

// NeedLeaderElection limits cache scans to the active controller-manager leader.
func (*ResourceMetrics) NeedLeaderElection() bool {
	return true
}

// Start refreshes resource counts until the manager stops.
func (m *ResourceMetrics) Start(ctx context.Context) error {
	ticker := time.NewTicker(resourceMetricsInterval)
	defer ticker.Stop()

	for {
		m.collect(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (m *ResourceMetrics) collect(ctx context.Context) {
	collectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	counts, err := collectResourceCounts(collectCtx, m.reader)
	if err != nil {
		m.logger.Error(err, "Failed to collect Polaris resource metrics")
		return
	}

	for _, count := range counts {
		m.managedResources.WithLabelValues(count.kind).Set(float64(count.total))
		m.unreadyResources.WithLabelValues(count.kind).Set(float64(count.unready))
	}
}

type resourceCount struct {
	kind    string
	total   int
	unready int
}

func collectResourceCounts(ctx context.Context, reader client.Reader) ([len(resourceKinds)]resourceCount, error) {
	var counts [len(resourceKinds)]resourceCount
	var err error

	catalogs := &polarisv1alpha1.PolarisCatalogList{}
	counts[0], err = countResourceKind(ctx, reader, resourceKinds[0], catalogs, func() []polarisv1alpha1.PolarisCatalog { return catalogs.Items }, func(resource *polarisv1alpha1.PolarisCatalog) []metav1.Condition { return resource.Status.Conditions })
	if err != nil {
		return counts, err
	}

	catalogRoles := &polarisv1alpha1.PolarisCatalogRoleList{}
	counts[1], err = countResourceKind(ctx, reader, resourceKinds[1], catalogRoles, func() []polarisv1alpha1.PolarisCatalogRole { return catalogRoles.Items }, func(resource *polarisv1alpha1.PolarisCatalogRole) []metav1.Condition {
		return resource.Status.Conditions
	})
	if err != nil {
		return counts, err
	}

	catalogRoleBindings := &polarisv1alpha1.PolarisCatalogRoleBindingList{}
	counts[2], err = countResourceKind(ctx, reader, resourceKinds[2], catalogRoleBindings, func() []polarisv1alpha1.PolarisCatalogRoleBinding { return catalogRoleBindings.Items }, func(resource *polarisv1alpha1.PolarisCatalogRoleBinding) []metav1.Condition {
		return resource.Status.Conditions
	})
	if err != nil {
		return counts, err
	}

	catalogRoleGrants := &polarisv1alpha1.PolarisCatalogRoleGrantList{}
	counts[3], err = countResourceKind(ctx, reader, resourceKinds[3], catalogRoleGrants, func() []polarisv1alpha1.PolarisCatalogRoleGrant { return catalogRoleGrants.Items }, func(resource *polarisv1alpha1.PolarisCatalogRoleGrant) []metav1.Condition {
		return resource.Status.Conditions
	})
	if err != nil {
		return counts, err
	}

	connections := &polarisv1alpha1.PolarisConnectionList{}
	counts[4], err = countResourceKind(ctx, reader, resourceKinds[4], connections, func() []polarisv1alpha1.PolarisConnection { return connections.Items }, func(resource *polarisv1alpha1.PolarisConnection) []metav1.Condition {
		return resource.Status.Conditions
	})
	if err != nil {
		return counts, err
	}

	genericTables := &polarisv1alpha1.PolarisGenericTableList{}
	counts[5], err = countResourceKind(ctx, reader, resourceKinds[5], genericTables, func() []polarisv1alpha1.PolarisGenericTable { return genericTables.Items }, func(resource *polarisv1alpha1.PolarisGenericTable) []metav1.Condition {
		return resource.Status.Conditions
	})
	if err != nil {
		return counts, err
	}

	namespaces := &polarisv1alpha1.PolarisNamespaceList{}
	counts[6], err = countResourceKind(ctx, reader, resourceKinds[6], namespaces, func() []polarisv1alpha1.PolarisNamespace { return namespaces.Items }, func(resource *polarisv1alpha1.PolarisNamespace) []metav1.Condition { return resource.Status.Conditions })
	if err != nil {
		return counts, err
	}

	policies := &polarisv1alpha1.PolarisPolicyList{}
	counts[7], err = countResourceKind(ctx, reader, resourceKinds[7], policies, func() []polarisv1alpha1.PolarisPolicy { return policies.Items }, func(resource *polarisv1alpha1.PolarisPolicy) []metav1.Condition { return resource.Status.Conditions })
	if err != nil {
		return counts, err
	}

	policyBindings := &polarisv1alpha1.PolarisPolicyBindingList{}
	counts[8], err = countResourceKind(ctx, reader, resourceKinds[8], policyBindings, func() []polarisv1alpha1.PolarisPolicyBinding { return policyBindings.Items }, func(resource *polarisv1alpha1.PolarisPolicyBinding) []metav1.Condition {
		return resource.Status.Conditions
	})
	if err != nil {
		return counts, err
	}

	principals := &polarisv1alpha1.PolarisPrincipalList{}
	counts[9], err = countResourceKind(ctx, reader, resourceKinds[9], principals, func() []polarisv1alpha1.PolarisPrincipal { return principals.Items }, func(resource *polarisv1alpha1.PolarisPrincipal) []metav1.Condition { return resource.Status.Conditions })
	if err != nil {
		return counts, err
	}

	principalRoles := &polarisv1alpha1.PolarisPrincipalRoleList{}
	counts[10], err = countResourceKind(ctx, reader, resourceKinds[10], principalRoles, func() []polarisv1alpha1.PolarisPrincipalRole { return principalRoles.Items }, func(resource *polarisv1alpha1.PolarisPrincipalRole) []metav1.Condition {
		return resource.Status.Conditions
	})
	if err != nil {
		return counts, err
	}

	principalRoleBindings := &polarisv1alpha1.PolarisPrincipalRoleBindingList{}
	counts[11], err = countResourceKind(ctx, reader, resourceKinds[11], principalRoleBindings, func() []polarisv1alpha1.PolarisPrincipalRoleBinding { return principalRoleBindings.Items }, func(resource *polarisv1alpha1.PolarisPrincipalRoleBinding) []metav1.Condition {
		return resource.Status.Conditions
	})
	if err != nil {
		return counts, err
	}

	tables := &polarisv1alpha1.PolarisTableList{}
	counts[12], err = countResourceKind(ctx, reader, resourceKinds[12], tables, func() []polarisv1alpha1.PolarisTable { return tables.Items }, func(resource *polarisv1alpha1.PolarisTable) []metav1.Condition { return resource.Status.Conditions })
	if err != nil {
		return counts, err
	}

	views := &polarisv1alpha1.PolarisViewList{}
	counts[13], err = countResourceKind(ctx, reader, resourceKinds[13], views, func() []polarisv1alpha1.PolarisView { return views.Items }, func(resource *polarisv1alpha1.PolarisView) []metav1.Condition { return resource.Status.Conditions })
	if err != nil {
		return counts, err
	}

	return counts, nil
}

func countResourceKind[T any](
	ctx context.Context,
	reader client.Reader,
	kind string,
	list client.ObjectList,
	resources func() []T,
	conditions func(*T) []metav1.Condition,
) (resourceCount, error) {
	if err := reader.List(ctx, list); err != nil {
		return resourceCount{}, fmt.Errorf("list %s resources: %w", kind, err)
	}

	items := resources()
	count := resourceCount{kind: kind, total: len(items)}
	for index := range items {
		if !meta.IsStatusConditionTrue(conditions(&items[index]), "Ready") {
			count.unready++
		}
	}
	return count, nil
}
