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

package accesstoken

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	v2 "github.com/rossigee/provider-gitea/apis/accesstoken/v2"
	v1beta1 "github.com/rossigee/provider-gitea/apis/v1beta1"
	"github.com/rossigee/provider-gitea/internal/clients"
	"github.com/rossigee/provider-gitea/internal/controller/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type mockTokenClient struct {
	testutil.NoopClient
	getFn    func(ctx context.Context, username string, id int64) (*clients.AccessToken, error)
	createFn func(ctx context.Context, username string, req *clients.CreateAccessTokenRequest) (*clients.AccessToken, error)
	updateFn func(ctx context.Context, username string, id int64, req *clients.UpdateAccessTokenRequest) (*clients.AccessToken, error)
	deleteFn func(ctx context.Context, username string, id int64) error
}

func (m *mockTokenClient) GetAccessToken(ctx context.Context, username string, id int64) (*clients.AccessToken, error) {
	if m.getFn != nil {
		return m.getFn(ctx, username, id)
	}
	return nil, nil
}
func (m *mockTokenClient) CreateAccessToken(ctx context.Context, username string, req *clients.CreateAccessTokenRequest) (*clients.AccessToken, error) {
	if m.createFn != nil {
		return m.createFn(ctx, username, req)
	}
	return nil, nil
}
func (m *mockTokenClient) UpdateAccessToken(ctx context.Context, username string, id int64, req *clients.UpdateAccessTokenRequest) (*clients.AccessToken, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, username, id, req)
	}
	return nil, nil
}
func (m *mockTokenClient) DeleteAccessToken(ctx context.Context, username string, id int64) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, username, id)
	}
	return nil
}

func TestObserve(t *testing.T) {
	t.Run("no external name returns not exists", func(t *testing.T) {
		ec := &externalClient{client: &mockTokenClient{}}
		cr := &v2.AccessToken{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tok"}}
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.False(t, obs.ResourceExists)
	})

	t.Run("404 returns not exists", func(t *testing.T) {
		ec := &externalClient{client: &mockTokenClient{
			getFn: func(ctx context.Context, username string, id int64) (*clients.AccessToken, error) {
				return nil, fmt.Errorf("API request failed with status 404: not found")
			},
		}}
		cr := &v2.AccessToken{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tok"}}
		meta.SetExternalName(cr, "alice/42")
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.False(t, obs.ResourceExists)
	})

	t.Run("existing matching token is up to date", func(t *testing.T) {
		ec := &externalClient{client: &mockTokenClient{
			getFn: func(ctx context.Context, username string, id int64) (*clients.AccessToken, error) {
				assert.Equal(t, "alice", username)
				assert.Equal(t, int64(42), id)
				return &clients.AccessToken{ID: 42, Name: "ci", Scopes: []string{"read:repository"}}, nil
			},
		}}
		cr := &v2.AccessToken{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tok"}}
		cr.Spec.ForProvider.Scopes = []string{"read:repository"}
		meta.SetExternalName(cr, "alice/42")
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, obs.ResourceExists)
		assert.True(t, obs.ResourceUpToDate)
	})

	t.Run("scope drift is not up to date", func(t *testing.T) {
		ec := &externalClient{client: &mockTokenClient{
			getFn: func(ctx context.Context, username string, id int64) (*clients.AccessToken, error) {
				return &clients.AccessToken{ID: 42, Name: "ci", Scopes: []string{"read:repository"}}, nil
			},
		}}
		cr := &v2.AccessToken{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tok"}}
		cr.Spec.ForProvider.Scopes = []string{"read:repository", "write:repository"}
		meta.SetExternalName(cr, "alice/42")
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, obs.ResourceExists)
		assert.False(t, obs.ResourceUpToDate)
	})
}

func TestCreate(t *testing.T) {
	ec := &externalClient{client: &mockTokenClient{
		createFn: func(ctx context.Context, username string, req *clients.CreateAccessTokenRequest) (*clients.AccessToken, error) {
			assert.Equal(t, "alice", username)
			assert.Equal(t, "ci", req.Name)
			return &clients.AccessToken{ID: 7, Name: "ci", Token: "gitea_once"}, nil
		},
	}}
	cr := &v2.AccessToken{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tok"}}
	cr.Spec.ForProvider.Username = "alice"
	cr.Spec.ForProvider.Name = "ci"
	cr.Spec.ForProvider.Scopes = []string{"read:repository"}
	created, err := ec.Create(context.Background(), cr)
	require.NoError(t, err)
	assert.Equal(t, "alice/7", meta.GetExternalName(cr))
	assert.Equal(t, []byte("gitea_once"), created.ConnectionDetails["token"])
}

func TestDelete(t *testing.T) {
	t.Run("missing token is success", func(t *testing.T) {
		ec := &externalClient{client: &mockTokenClient{
			getFn: func(ctx context.Context, username string, id int64) (*clients.AccessToken, error) {
				return nil, fmt.Errorf("API request failed with status 404: not found")
			},
		}}
		cr := &v2.AccessToken{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tok"}}
		meta.SetExternalName(cr, "alice/42")
		_, err := ec.Delete(context.Background(), cr)
		require.NoError(t, err)
	})

	t.Run("existing token is deleted", func(t *testing.T) {
		var deleted bool
		ec := &externalClient{client: &mockTokenClient{
			getFn: func(ctx context.Context, username string, id int64) (*clients.AccessToken, error) {
				return &clients.AccessToken{ID: 42}, nil
			},
			deleteFn: func(ctx context.Context, username string, id int64) error {
				deleted = true
				return nil
			},
		}}
		cr := &v2.AccessToken{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tok"}}
		meta.SetExternalName(cr, "alice/42")
		_, err := ec.Delete(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, deleted)
	})
}

func TestList(t *testing.T) {
	ctx := context.Background()

	t.Run("rejects non-Gitea ProviderConfig", func(t *testing.T) {
		ec := &externalClient{client: &mockTokenClient{}}

		var pc resource.ProviderConfig

		_, err := ec.List(ctx, pc, resource.ExternalListScope{"username": "alice"}, "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not a Gitea ProviderConfig")
	})

	t.Run("requires a username scope", func(t *testing.T) {
		ec := &externalClient{client: &mockTokenClient{}}
		pc := &v1beta1.ProviderConfig{}

		_, err := ec.List(ctx, pc, nil, "")
		require.ErrorIs(t, err, resource.ErrScopeRequired)
	})

	t.Run("lists members of the scoped user", func(t *testing.T) {
		srv := testutil.UserDiscoveryServer(t, []string{"alice"},
			func(w http.ResponseWriter, r *http.Request, username string) bool {
				_, _ = fmt.Fprint(w, `[{"id":7}]`)
				return true
			})
		kube, pc := testutil.DiscoveryKube(t, srv.URL)
		ec := &externalClient{client: &mockTokenClient{}, kube: kube}

		result, err := ec.List(ctx, pc, resource.ExternalListScope{"username": "alice"}, "")
		require.NoError(t, err)
		require.Len(t, result.Items, 1)
		assert.Equal(t, "alice/7", result.Items[0].ExternalName)
		assert.Equal(t, resource.ExternalListScope{"username": "alice"}, result.Items[0].Scope)
	})

	t.Run("lists users as scopes", func(t *testing.T) {
		srv := testutil.UserDiscoveryServer(t, []string{"alice", "bob"},
			func(w http.ResponseWriter, r *http.Request, username string) bool {
				return false
			})
		kube, pc := testutil.DiscoveryKube(t, srv.URL)
		ec := &externalClient{client: &mockTokenClient{}, kube: kube}

		result, err := ec.ListScopes(ctx, pc, nil, "")
		require.NoError(t, err)
		assert.ElementsMatch(t, []resource.ExternalListScope{
			{"username": "alice"},
			{"username": "bob"},
		}, result.Scopes)
		assert.Empty(t, result.NextPageToken)
	})

	t.Run("rejects invalid page tokens when listing scopes", func(t *testing.T) {
		ec := &externalClient{client: &mockTokenClient{}}
		pc := &v1beta1.ProviderConfig{}

		for _, token := range []string{"abc", "0", "bogus:1"} {
			_, err := ec.ListScopes(ctx, pc, nil, token)
			require.Error(t, err, "token %q", token)
		}
	})

	t.Run("propagates item listing errors", func(t *testing.T) {
		srv := testutil.UserDiscoveryServer(t, []string{"alice"},
			func(w http.ResponseWriter, r *http.Request, username string) bool {
				w.WriteHeader(http.StatusInternalServerError)
				return true
			})
		kube, pc := testutil.DiscoveryKube(t, srv.URL)
		ec := &externalClient{client: &mockTokenClient{}, kube: kube}

		_, err := ec.List(ctx, pc, resource.ExternalListScope{"username": "alice"}, "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to list access tokens")
	})
}
