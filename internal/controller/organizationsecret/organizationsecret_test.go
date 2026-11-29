/*
Copyright 2024 The Crossplane Authors.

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

package organizationsecret

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	v2 "github.com/rossigee/provider-gitea/apis/organizationsecret/v2"
	v1beta1 "github.com/rossigee/provider-gitea/apis/v1beta1"
	"github.com/rossigee/provider-gitea/internal/clients"
	"github.com/rossigee/provider-gitea/internal/controller/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

type mockOrgSecretClient struct {
	testutil.NoopClient
	getFn    func(ctx context.Context, org, name string) (*clients.OrganizationSecret, error)
	createFn func(ctx context.Context, org, name string, req *clients.CreateOrganizationSecretRequest) error
	updateFn func(ctx context.Context, org, name string, req *clients.CreateOrganizationSecretRequest) error
	deleteFn func(ctx context.Context, org, name string) error
}

func (m *mockOrgSecretClient) GetOrganizationSecret(ctx context.Context, org, name string) (*clients.OrganizationSecret, error) {
	if m.getFn != nil {
		return m.getFn(ctx, org, name)
	}
	return nil, nil
}
func (m *mockOrgSecretClient) CreateOrganizationSecret(ctx context.Context, org, name string, req *clients.CreateOrganizationSecretRequest) error {
	if m.createFn != nil {
		return m.createFn(ctx, org, name, req)
	}
	return nil
}
func (m *mockOrgSecretClient) UpdateOrganizationSecret(ctx context.Context, org, name string, req *clients.CreateOrganizationSecretRequest) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, org, name, req)
	}
	return nil
}
func (m *mockOrgSecretClient) DeleteOrganizationSecret(ctx context.Context, org, name string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, org, name)
	}
	return nil
}

func testExternal() *externalClient {
	return &externalClient{kube: fake.NewClientBuilder().Build(), client: &mockOrgSecretClient{}}
}

func TestObserve(t *testing.T) {
	t.Run("no external name returns not exists", func(t *testing.T) {
		ec := testExternal()
		cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.False(t, obs.ResourceExists)
	})

	t.Run("404 returns not exists", func(t *testing.T) {
		ec := testExternal()
		ec.client = &mockOrgSecretClient{
			getFn: func(ctx context.Context, org, name string) (*clients.OrganizationSecret, error) {
				return nil, fmt.Errorf("API request failed with status 404: not found")
			},
		}
		cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
		meta.SetExternalName(cr, "acme/TOKEN")
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.False(t, obs.ResourceExists)
	})

	existingSecret := func(ec *externalClient) {
		ec.client = &mockOrgSecretClient{
			getFn: func(ctx context.Context, org, name string) (*clients.OrganizationSecret, error) {
				assert.Equal(t, "acme", org)
				assert.Equal(t, "TOKEN", name)
				return &clients.OrganizationSecret{Name: "TOKEN"}, nil
			},
		}
	}
	newCR := func(value string) *v2.OrganizationSecret {
		cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
		cr.Spec.ForProvider.Data = &value
		meta.SetExternalName(cr, "acme/TOKEN")
		return cr
	}

	t.Run("existing secret without a recorded fingerprint is not up to date", func(t *testing.T) {
		ec := testExternal()
		existingSecret(ec)
		obs, err := ec.Observe(context.Background(), newCR("s3cr3t"))
		require.NoError(t, err)
		assert.True(t, obs.ResourceExists)
		assert.False(t, obs.ResourceUpToDate)
	})

	t.Run("matching fingerprint is up to date", func(t *testing.T) {
		ec := testExternal()
		existingSecret(ec)
		cr := newCR("s3cr3t")
		_, fingerprint, err := ec.resolveSecretValue(context.Background(), cr)
		require.NoError(t, err)
		cr.Status.AtProvider.ValueFingerprint = &fingerprint

		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, obs.ResourceExists)
		assert.True(t, obs.ResourceUpToDate)
		require.NotNil(t, cr.Status.AtProvider.ValueFingerprint)
		assert.Equal(t, fingerprint, *cr.Status.AtProvider.ValueFingerprint)
	})

	t.Run("changed inline value is out of date", func(t *testing.T) {
		ec := testExternal()
		existingSecret(ec)
		old := newCR("old-value")
		_, fingerprint, err := ec.resolveSecretValue(context.Background(), old)
		require.NoError(t, err)

		cr := newCR("new-value")
		cr.Status.AtProvider.ValueFingerprint = &fingerprint
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, obs.ResourceExists)
		assert.False(t, obs.ResourceUpToDate)
	})

	t.Run("deleted resource is not blocked by a missing source secret", func(t *testing.T) {
		ec := testExternal()
		existingSecret(ec)
		cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
		cr.Spec.ForProvider.DataFrom = &v2.DataFromSource{
			SecretKeyRef: &v2.SecretKeySelector{Name: "missing", Key: "token"},
		}
		meta.SetExternalName(cr, "acme/TOKEN")
		now := metav1.Now()
		cr.SetDeletionTimestamp(&now)

		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, obs.ResourceExists)
	})
}

func TestResolveSecretValueNamespace(t *testing.T) {
	t.Run("secret reference in another namespace is rejected", func(t *testing.T) {
		ec := testExternal()
		cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
		cr.Spec.ForProvider.DataFrom = &v2.DataFromSource{
			SecretKeyRef: &v2.SecretKeySelector{Name: "app-secrets", Namespace: "tenant-b", Key: "token"},
		}
		_, _, err := ec.resolveSecretValue(context.Background(), cr)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "must match the resource namespace")
		assert.Contains(t, err.Error(), "allowedSecretNamespaces")
	})

	t.Run("secret reference in a ProviderConfig-allowed namespace is resolved", func(t *testing.T) {
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: "tenant-b", Name: "app-secrets"},
			Data:       map[string][]byte{"token": []byte("s3cret")},
		}
		ec := &externalClient{
			kube:                    fake.NewClientBuilder().WithObjects(secret).Build(),
			client:                  &mockOrgSecretClient{},
			allowedSecretNamespaces: []string{"tenant-b"},
		}
		cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
		cr.Spec.ForProvider.DataFrom = &v2.DataFromSource{
			SecretKeyRef: &v2.SecretKeySelector{Name: "app-secrets", Namespace: "tenant-b", Key: "token"},
		}

		value, fingerprint, err := ec.resolveSecretValue(context.Background(), cr)
		require.NoError(t, err)
		assert.Equal(t, "s3cret", value)
		assert.Contains(t, fingerprint, "tenant-b/app-secrets/token@")
	})
}

func TestConnectPropagatesAllowedSecretNamespaces(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v1beta1.AddToScheme(scheme))

	pc := &v1beta1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "test-pc"},
		Spec: v1beta1.ProviderConfigSpec{
			BaseURL: "https://gitea.example.com",
			Credentials: v1beta1.ProviderCredentials{
				Source: "Secret",
				SecretRef: &v1beta1.SecretReference{
					Namespace: "default",
					Name:      "gitea-creds",
					Key:       "token",
				},
			},
			AllowedSecretNamespaces: []string{"tenant-b"},
		},
	}
	creds := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "gitea-creds"},
		Data:       map[string][]byte{"token": []byte("test-token")},
	}
	kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(pc, creds).Build()

	cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
	cr.Spec.ProviderConfigReference = &xpv1.ProviderConfigReference{Name: pc.Name}

	ext, err := (&connector{kube: kube}).Connect(context.Background(), cr)
	require.NoError(t, err)
	ec, ok := ext.(*externalClient)
	require.True(t, ok)
	assert.Equal(t, []string{"tenant-b"}, ec.allowedSecretNamespaces)
}

func TestCreate(t *testing.T) {
	ec := testExternal()
	ec.client = &mockOrgSecretClient{
		createFn: func(ctx context.Context, org, name string, req *clients.CreateOrganizationSecretRequest) error {
			assert.Equal(t, "acme", org)
			assert.Equal(t, "TOKEN", name)
			assert.Equal(t, "s3cret", req.Data)
			return nil
		},
	}
	cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
	cr.Spec.ForProvider.Organization = "acme"
	cr.Spec.ForProvider.SecretName = "TOKEN"
	data := "s3cret"
	cr.Spec.ForProvider.Data = &data
	_, err := ec.Create(context.Background(), cr)
	require.NoError(t, err)
	assert.Equal(t, "acme/TOKEN", meta.GetExternalName(cr))
}

func TestDelete(t *testing.T) {
	t.Run("missing secret is success", func(t *testing.T) {
		ec := testExternal()
		ec.client = &mockOrgSecretClient{
			getFn: func(ctx context.Context, org, name string) (*clients.OrganizationSecret, error) {
				return nil, fmt.Errorf("API request failed with status 404: not found")
			},
		}
		cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
		meta.SetExternalName(cr, "acme/TOKEN")
		_, err := ec.Delete(context.Background(), cr)
		require.NoError(t, err)
	})

	t.Run("existing secret is deleted", func(t *testing.T) {
		var deleted bool
		ec := testExternal()
		ec.client = &mockOrgSecretClient{
			getFn: func(ctx context.Context, org, name string) (*clients.OrganizationSecret, error) {
				return &clients.OrganizationSecret{Name: "TOKEN"}, nil
			},
			deleteFn: func(ctx context.Context, org, name string) error {
				deleted = true
				return nil
			},
		}
		cr := &v2.OrganizationSecret{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "s"}}
		meta.SetExternalName(cr, "acme/TOKEN")
		_, err := ec.Delete(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, deleted)
	})
}

func TestList(t *testing.T) {
	ctx := context.Background()

	t.Run("rejects non-Gitea ProviderConfig", func(t *testing.T) {
		ec := &externalClient{client: &mockOrgSecretClient{}}

		var pc resource.ProviderConfig

		_, err := ec.List(ctx, pc, resource.ExternalListScope{"organization": "acme"}, "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not a Gitea ProviderConfig")
	})

	t.Run("requires a organization scope", func(t *testing.T) {
		ec := &externalClient{client: &mockOrgSecretClient{}}
		pc := &v1beta1.ProviderConfig{}

		_, err := ec.List(ctx, pc, nil, "")
		require.ErrorIs(t, err, resource.ErrScopeRequired)
	})

	t.Run("lists members of the scoped organization", func(t *testing.T) {
		srv := testutil.OrgDiscoveryServer(t, []string{"acme"},
			func(w http.ResponseWriter, r *http.Request, org string) bool {
				_, _ = fmt.Fprint(w, `[{"name":"TOKEN"}]`)
				return true
			})
		kube, pc := testutil.DiscoveryKube(t, srv.URL)
		ec := &externalClient{client: &mockOrgSecretClient{}, kube: kube}

		result, err := ec.List(ctx, pc, resource.ExternalListScope{"organization": "acme"}, "")
		require.NoError(t, err)
		require.Len(t, result.Items, 1)
		assert.Equal(t, "acme/TOKEN", result.Items[0].ExternalName)
		assert.Equal(t, resource.ExternalListScope{"organization": "acme"}, result.Items[0].Scope)
	})

	t.Run("lists organizations as scopes", func(t *testing.T) {
		srv := testutil.OrgDiscoveryServer(t, []string{"acme", "globex"},
			func(w http.ResponseWriter, r *http.Request, org string) bool {
				return false
			})
		kube, pc := testutil.DiscoveryKube(t, srv.URL)
		ec := &externalClient{client: &mockOrgSecretClient{}, kube: kube}

		result, err := ec.ListScopes(ctx, pc, nil, "")
		require.NoError(t, err)
		assert.ElementsMatch(t, []resource.ExternalListScope{
			{"organization": "acme"},
			{"organization": "globex"},
		}, result.Scopes)
		assert.Empty(t, result.NextPageToken)
	})

	t.Run("rejects invalid page tokens when listing scopes", func(t *testing.T) {
		ec := &externalClient{client: &mockOrgSecretClient{}}
		pc := &v1beta1.ProviderConfig{}

		for _, token := range []string{"abc", "0", "bogus:1"} {
			_, err := ec.ListScopes(ctx, pc, nil, token)
			require.Error(t, err, "token %q", token)
		}
	})

	t.Run("propagates item listing errors", func(t *testing.T) {
		srv := testutil.OrgDiscoveryServer(t, []string{"acme"},
			func(w http.ResponseWriter, r *http.Request, org string) bool {
				w.WriteHeader(http.StatusInternalServerError)
				return true
			})
		kube, pc := testutil.DiscoveryKube(t, srv.URL)
		ec := &externalClient{client: &mockOrgSecretClient{}, kube: kube}

		_, err := ec.List(ctx, pc, resource.ExternalListScope{"organization": "acme"}, "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to list secrets")
	})
}
