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

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	defaultPolarisURL = "http://polaris.polaris.svc.cluster.local:8181"
	defaultRealm      = "POLARIS"
	oauthScope        = "PRINCIPAL_ROLE:ALL"
)

type responseQuery struct {
	resource string
	path     string
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
}

func main() {
	polarisURL := flag.String("url", envOr("POLARIS_URL", defaultPolarisURL), "Polaris API base URL")
	realm := flag.String("realm", envOr("POLARIS_REALM", defaultRealm), "Polaris realm")
	flag.Parse()

	clientID := os.Getenv("POLARIS_CLIENT_ID")
	clientSecret := os.Getenv("POLARIS_CLIENT_SECRET")
	if err := run(context.Background(), *polarisURL, *realm, clientID, clientSecret); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, rawURL, realm, clientID, clientSecret string) error {
	if clientID == "" || clientSecret == "" {
		return errors.New("set POLARIS_CLIENT_ID and POLARIS_CLIENT_SECRET")
	}

	baseURL, err := url.Parse(rawURL)
	if err != nil || baseURL.Host == "" || (baseURL.Scheme != "http" && baseURL.Scheme != "https") {
		return fmt.Errorf("invalid Polaris API URL %q: expected an http(s) URL with a host", rawURL)
	}

	httpClient := &http.Client{Timeout: 15 * time.Second}
	token, err := accessToken(ctx, httpClient, baseURL, realm, clientID, clientSecret)
	if err != nil {
		return err
	}

	queries := acceptanceQueries()
	fmt.Printf("Polaris API: %s\nRealm: %s\n", strings.TrimRight(baseURL.String(), "/"), realm)
	for _, query := range queries {
		endpoint := *baseURL
		endpoint.Path = strings.TrimRight(baseURL.Path, "/") + query.path
		endpoint.RawPath = ""
		if query.resource == "PolarisPolicyBinding" {
			endpoint.RawQuery = url.Values{"namespace": {"acceptance-fixture"}}.Encode()
		}

		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
		if err != nil {
			return fmt.Errorf("create %s request: %w", query.resource, err)
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Polaris-Realm", realm)

		response, err := httpClient.Do(request)
		if err != nil {
			return fmt.Errorf("query %s: %w", query.resource, err)
		}
		body, readErr := io.ReadAll(response.Body)
		closeErr := response.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read %s response: %w", query.resource, readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close %s response: %w", query.resource, closeErr)
		}

		fmt.Printf("\n## %s\nGET %s\nHTTP %d\n", query.resource, query.path, response.StatusCode)
		printJSON(body)
		if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
			return fmt.Errorf("polaris returned HTTP %d for %s", response.StatusCode, query.resource)
		}
	}
	return nil
}

func accessToken(
	ctx context.Context,
	client *http.Client,
	baseURL *url.URL,
	realm, clientID, clientSecret string,
) (string, error) {
	endpoint := *baseURL
	endpoint.Path = strings.TrimRight(baseURL.Path, "/") + "/api/catalog/v1/oauth/tokens"
	endpoint.RawPath = ""
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"scope":         {oauthScope},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("create Polaris token request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Polaris-Realm", realm)

	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("request Polaris token: %w", err)
	}
	body, readErr := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	if readErr != nil {
		return "", fmt.Errorf("read Polaris token response: %w", readErr)
	}
	if closeErr != nil {
		return "", fmt.Errorf("close Polaris token response: %w", closeErr)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf(
			"polaris token request returned HTTP %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(body)),
		)
	}

	var token tokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		return "", fmt.Errorf("decode Polaris token response: %w", err)
	}
	if token.AccessToken == "" {
		return "", errors.New("polaris token response did not contain access_token")
	}
	return token.AccessToken, nil
}

func acceptanceQueries() []responseQuery {
	return []responseQuery{
		{resource: "PolarisConnection (authenticated API probe)", path: "/api/management/v1/catalogs"},
		{resource: "PolarisCatalog", path: "/api/management/v1/catalogs/acceptance-warehouse"},
		{resource: "PolarisNamespace", path: "/api/catalog/v1/acceptance-warehouse/namespaces/acceptance-fixture"},
		{resource: "PolarisPrincipal", path: "/api/management/v1/principals/acceptance-reader"},
		{resource: "PolarisPrincipalRole", path: "/api/management/v1/principal-roles/acceptance-reader-principal-role"},
		{resource: "PolarisPrincipalRoleBinding", path: "/api/management/v1/principals/acceptance-reader/principal-roles"},
		{
			resource: "PolarisCatalogRole",
			path:     "/api/management/v1/catalogs/acceptance-warehouse/catalog-roles/acceptance-reader-catalog-role",
		},
		{
			resource: "PolarisCatalogRoleBinding",
			path:     "/api/management/v1/principal-roles/acceptance-reader-principal-role/catalog-roles/acceptance-warehouse",
		},
		{
			resource: "PolarisCatalogRoleGrant",
			path:     "/api/management/v1/catalogs/acceptance-warehouse/catalog-roles/acceptance-reader-catalog-role/grants",
		},
		{
			resource: "PolarisPolicy",
			path: "/api/catalog/polaris/v1/acceptance-warehouse/namespaces/" +
				"acceptance-fixture/policies/acceptance-compaction",
		},
		{resource: "PolarisPolicyBinding", path: "/api/catalog/polaris/v1/acceptance-warehouse/applicable-policies"},
		{
			resource: "PolarisGenericTable",
			path: "/api/catalog/polaris/v1/acceptance-warehouse/namespaces/" +
				"acceptance-fixture/generic-tables/acceptance-reference-codes",
		},
		{
			resource: "PolarisTable",
			path:     "/api/catalog/v1/acceptance-warehouse/namespaces/acceptance-fixture/tables/acceptance-transactions",
		},
		{
			resource: "PolarisView",
			path:     "/api/catalog/v1/acceptance-warehouse/namespaces/acceptance-fixture/views/acceptance-summary",
		},
	}
}

func printJSON(body []byte) {
	var formatted bytes.Buffer
	if err := json.Indent(&formatted, body, "", "  "); err != nil {
		fmt.Println(string(body))
		return
	}
	fmt.Println(formatted.String())
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
