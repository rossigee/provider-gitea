/*
Copyright 2026 The Crossplane Authors.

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

// Package secretref resolves Kubernetes Secrets referenced by managed
// resources and enforces the namespace allowlist from the ProviderConfig.
package secretref

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Namespace returns the namespace from which a referenced Secret may be read.
// A managed resource may always read Secrets in its own namespace. A
// reference to another namespace is permitted only when that namespace is
// explicitly listed in allowedNamespaces, taken from the ProviderConfig.
func Namespace(resourceNamespace, refNamespace string, allowedNamespaces []string) (string, error) {
	if refNamespace == "" || refNamespace == resourceNamespace {
		return resourceNamespace, nil
	}
	for _, ns := range allowedNamespaces {
		if ns == refNamespace {
			return refNamespace, nil
		}
	}
	return "", fmt.Errorf("namespace %q must match the resource namespace %q or be listed in ProviderConfig.spec.allowedSecretNamespaces", refNamespace, resourceNamespace)
}

// Value returns the value of key in the named Secret and a fingerprint of the
// source. The fingerprint contains no secret material.
func Value(ctx context.Context, kube client.Client, namespace, name, key string) (value string, fingerprint string, err error) {
	var secret corev1.Secret
	if err := kube.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, &secret); err != nil {
		return "", "", err
	}
	val, ok := secret.Data[key]
	if !ok {
		return "", "", fmt.Errorf("key %q not found in secret", key)
	}
	return string(val), fmt.Sprintf("%s/%s/%s@%s", namespace, name, key, secret.ResourceVersion), nil
}
