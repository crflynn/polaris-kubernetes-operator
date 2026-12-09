//go:build e2e
// +build e2e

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

package e2e

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

const (
	polarisServerNamespace = "polaris"
	polarisAPIServicePort  = "8181"
	polarisRealm           = "POLARIS"
	polarisOAuthScope      = "PRINCIPAL_ROLE:ALL"
	maxPolarisResponseSize = 1 << 20
)

type polarisResourceQuery struct {
	resource           string
	path               string
	query              string
	contains           []string
	containsSubstring  []string
	expectedStatusCode int
}

var polarisResourceQueries = []polarisResourceQuery{
	{
		resource: "PolarisConnection",
		path:     "/api/management/v1/catalogs",
		contains: []string{"e2e-warehouse"},
	},
	{
		resource: "PolarisCatalog",
		path:     "/api/management/v1/catalogs/e2e-warehouse",
		contains: []string{"e2e-warehouse"},
	},
	{
		resource: "PolarisCatalog (external ICEBERG_REST)",
		path:     "/api/management/v1/catalogs/e2e-external",
		contains: []string{"e2e-external"},
	},
	{
		resource: "PolarisNamespace",
		path:     "/api/catalog/v1/e2e-warehouse/namespaces/e2e-fixture",
		contains: []string{"e2e-fixture"},
	},
	{
		resource: "PolarisPrincipal",
		path:     "/api/management/v1/principals/e2e-reader",
		contains: []string{"e2e-reader"},
	},
	{
		resource: "PolarisPrincipalRole",
		path:     "/api/management/v1/principal-roles/e2e-reader-principal-role",
		contains: []string{"e2e-reader-principal-role"},
	},
	{
		resource: "PolarisPrincipalRoleBinding",
		path:     "/api/management/v1/principals/e2e-reader/principal-roles",
		contains: []string{"e2e-reader-principal-role"},
	},
	{
		resource: "PolarisCatalogRole",
		path:     "/api/management/v1/catalogs/e2e-warehouse/catalog-roles/e2e-reader-catalog-role",
		contains: []string{"e2e-reader-catalog-role"},
	},
	{
		resource: "PolarisCatalogRoleBinding",
		path:     "/api/management/v1/principal-roles/e2e-reader-principal-role/catalog-roles/e2e-warehouse",
		contains: []string{"e2e-reader-catalog-role"},
	},
	{
		resource: "PolarisCatalogRoleGrant",
		path:     "/api/management/v1/catalogs/e2e-warehouse/catalog-roles/e2e-reader-catalog-role/grants",
		contains: []string{"CATALOG_READ_PROPERTIES"},
	},
	{
		resource: "PolarisPolicy",
		path: "/api/catalog/polaris/v1/e2e-warehouse/namespaces/" +
			"e2e-fixture/policies/e2e-compaction",
		contains: []string{"e2e-compaction"},
	},
	{
		resource: "PolarisPolicyBinding",
		path:     "/api/catalog/polaris/v1/e2e-warehouse/applicable-policies",
		query:    url.Values{"namespace": {"e2e-fixture"}}.Encode(),
		contains: []string{"e2e-compaction"},
	},
	{
		resource: "PolarisGenericTable",
		path: "/api/catalog/polaris/v1/e2e-warehouse/namespaces/" +
			"e2e-fixture/generic-tables/e2e-reference-codes",
		contains: []string{"e2e-reference-codes"},
	},
	{
		resource:          "PolarisTable",
		path:              "/api/catalog/v1/e2e-warehouse/namespaces/e2e-fixture/tables/e2e-transactions",
		containsSubstring: []string{"s3://polaris-e2e/warehouse/e2e-fixture/e2e-transactions"},
	},
	{
		resource:          "PolarisView",
		path:              "/api/catalog/v1/e2e-warehouse/namespaces/e2e-fixture/views/e2e-summary",
		containsSubstring: []string{"s3://polaris-e2e/warehouse/e2e-fixture/e2e-summary"},
	},
}

func verifyPolarisResourcesFromAPI() error {
	return verifyPolarisAPIQueries(polarisResourceQueries)
}

func verifyPolarisResourceDeletedFromAPI(resource, path string) error {
	return verifyPolarisAPIQueries([]polarisResourceQuery{{
		resource:           resource,
		path:               path,
		expectedStatusCode: http.StatusNotFound,
	}})
}

func verifyPolarisAPIQueries(queries []polarisResourceQuery) error {
	clientID, err := polarisAdminSecretValue("client-id")
	if err != nil {
		return err
	}
	clientSecret, err := polarisAdminSecretValue("client-secret")
	if err != nil {
		return err
	}

	portForward, err := startPolarisPortForward()
	if err != nil {
		return err
	}
	defer portForward.close()

	baseURL, err := url.Parse("http://" + portForward.address)
	if err != nil {
		return fmt.Errorf("parse Polaris API URL: %w", err)
	}
	client := &http.Client{Timeout: 15 * time.Second}
	token, err := polarisAccessToken(client, baseURL, clientID, clientSecret)
	if err != nil {
		return err
	}

	for _, query := range queries {
		endpoint := *baseURL
		endpoint.Path = query.path
		endpoint.RawQuery = query.query
		request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
		if err != nil {
			return fmt.Errorf("create %s API request: %w", query.resource, err)
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Polaris-Realm", polarisRealm)

		response, err := client.Do(request)
		if err != nil {
			return fmt.Errorf("query Polaris %s API: %w", query.resource, err)
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, maxPolarisResponseSize+1))
		closeErr := response.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read Polaris %s response: %w", query.resource, readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close Polaris %s response: %w", query.resource, closeErr)
		}
		if len(body) > maxPolarisResponseSize {
			return fmt.Errorf("Polaris %s response exceeds %d bytes", query.resource, maxPolarisResponseSize)
		}
		if query.expectedStatusCode != 0 {
			if response.StatusCode != query.expectedStatusCode {
				return fmt.Errorf("Polaris %s API returned HTTP %d, want %d",
					query.resource, response.StatusCode, query.expectedStatusCode)
			}
			if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
				continue
			}
		} else if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
			return fmt.Errorf("Polaris %s API returned HTTP %d", query.resource, response.StatusCode)
		}

		var payload any
		if err := json.Unmarshal(body, &payload); err != nil {
			return fmt.Errorf("decode Polaris %s response: %w", query.resource, err)
		}
		for _, expected := range query.contains {
			if !polarisJSONContainsString(payload, expected) {
				return fmt.Errorf("Polaris %s response does not contain %q", query.resource, expected)
			}
		}
		for _, expected := range query.containsSubstring {
			if !polarisJSONContainsSubstring(payload, expected) {
				return fmt.Errorf("Polaris %s response does not contain %q", query.resource, expected)
			}
		}

	}
	return nil
}

func polarisAdminSecretValue(key string) (string, error) {
	command := exec.Command("kubectl", "get", "secret", "polaris-admin", "--namespace", "polaris-e2e",
		"-o", "jsonpath={.data."+key+"}")
	encoded, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("read Polaris admin secret key %q: %w", key, err)
	}
	value, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
	if err != nil {
		return "", fmt.Errorf("decode Polaris admin secret key %q: %w", key, err)
	}
	if len(value) == 0 {
		return "", fmt.Errorf("Polaris admin secret key %q is empty", key)
	}
	return string(value), nil
}

func polarisAccessToken(client *http.Client, baseURL *url.URL, clientID, clientSecret string) (string, error) {
	endpoint := *baseURL
	endpoint.Path = "/api/catalog/v1/oauth/tokens"
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"scope":         {polarisOAuthScope},
	}
	request, err := http.NewRequest(http.MethodPost, endpoint.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("create Polaris token request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Polaris-Realm", polarisRealm)

	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("request Polaris access token: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("Polaris token endpoint returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxPolarisResponseSize+1))
	if err != nil {
		return "", fmt.Errorf("read Polaris token response: %w", err)
	}
	if len(body) > maxPolarisResponseSize {
		return "", fmt.Errorf("Polaris token response exceeds %d bytes", maxPolarisResponseSize)
	}
	var tokenResponse struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tokenResponse); err != nil {
		return "", fmt.Errorf("decode Polaris token response: %w", err)
	}
	if tokenResponse.AccessToken == "" {
		return "", fmt.Errorf("Polaris token response did not contain access_token")
	}
	return tokenResponse.AccessToken, nil
}

func polarisJSONContainsString(value any, expected string) bool {
	switch value := value.(type) {
	case string:
		return value == expected
	case []any:
		for _, item := range value {
			if polarisJSONContainsString(item, expected) {
				return true
			}
		}
	case map[string]any:
		for _, item := range value {
			if polarisJSONContainsString(item, expected) {
				return true
			}
		}
	}
	return false
}

func polarisJSONContainsSubstring(value any, expected string) bool {
	switch value := value.(type) {
	case string:
		return strings.Contains(value, expected)
	case []any:
		for _, item := range value {
			if polarisJSONContainsSubstring(item, expected) {
				return true
			}
		}
	case map[string]any:
		for _, item := range value {
			if polarisJSONContainsSubstring(item, expected) {
				return true
			}
		}
	}
	return false
}

type polarisPortForward struct {
	address string
	cancel  context.CancelFunc
	done    <-chan error
}

func startPolarisPortForward() (*polarisPortForward, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("reserve a local port for Polaris API access: %w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		return nil, fmt.Errorf("release reserved Polaris API port: %w", err)
	}
	address := fmt.Sprintf("127.0.0.1:%d", port)

	ctx, cancel := context.WithCancel(context.Background())
	command := exec.CommandContext(ctx, "kubectl", "port-forward", "--address=127.0.0.1",
		"--namespace", polarisServerNamespace, "service/polaris",
		fmt.Sprintf("%d:%s", port, polarisAPIServicePort))
	command.Stdout = io.Discard
	command.Stderr = io.Discard
	if err := command.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("start Polaris API port-forward: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			cancel()
			return nil, fmt.Errorf("Polaris API port-forward exited: %w", err)
		default:
		}
		connection, err := net.DialTimeout("tcp", address, 100*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return &polarisPortForward{address: address, cancel: cancel, done: done}, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	<-done
	return nil, fmt.Errorf("Polaris API port-forward did not start listening on %s", address)
}

func (portForward *polarisPortForward) close() {
	portForward.cancel()
	<-portForward.done
}
