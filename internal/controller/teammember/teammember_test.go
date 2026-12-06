// Copyright 2024 The Crossplane Authors.
// SPDX-License-Identifier: Apache-2.0

package teammember

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	v2 "github.com/rossigee/provider-gitea/apis/teammember/v2"
	v1beta1 "github.com/rossigee/provider-gitea/apis/v1beta1"
	"github.com/rossigee/provider-gitea/internal/clients"
	"github.com/rossigee/provider-gitea/internal/controller/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type mockTeamMemberClient struct {
	testutil.NoopClient
	listTeamsFn func(ctx context.Context, org string) ([]*clients.Team, error)
	getFn       func(ctx context.Context, teamID int64, username string) (*clients.TeamMember, error)
	addFn       func(ctx context.Context, teamID int64, username string) error
	removeFn    func(ctx context.Context, teamID int64, username string) error
	listFn      func(ctx context.Context, teamID int64) ([]*clients.TeamMember, error)
}

func (m *mockTeamMemberClient) ListOrganizationTeams(ctx context.Context, org string) ([]*clients.Team, error) {
	if m.listTeamsFn != nil {
		return m.listTeamsFn(ctx, org)
	}
	return []*clients.Team{{ID: 7, Name: "agents"}}, nil
}

func (m *mockTeamMemberClient) GetTeamMember(ctx context.Context, teamID int64, username string) (*clients.TeamMember, error) {
	if m.getFn != nil {
		return m.getFn(ctx, teamID, username)
	}
	return nil, nil
}
func (m *mockTeamMemberClient) AddTeamMember(ctx context.Context, teamID int64, username string) error {
	if m.addFn != nil {
		return m.addFn(ctx, teamID, username)
	}
	return nil
}
func (m *mockTeamMemberClient) RemoveTeamMember(ctx context.Context, teamID int64, username string) error {
	if m.removeFn != nil {
		return m.removeFn(ctx, teamID, username)
	}
	return nil
}
func (m *mockTeamMemberClient) ListTeamMembers(ctx context.Context, teamID int64) ([]*clients.TeamMember, error) {
	if m.listFn != nil {
		return m.listFn(ctx, teamID)
	}
	return nil, nil
}

func agentsTeam() []*clients.Team {
	return []*clients.Team{{ID: 50, Name: "agents"}}
}

func TestObserve(t *testing.T) {
	t.Run("no external name returns not exists", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.False(t, obs.ResourceExists)
	})

	t.Run("unknown team returns not exists", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) {
				return nil, nil
			},
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		meta.SetExternalName(cr, "acme/agents/alice")
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.False(t, obs.ResourceExists)
	})

	t.Run("404 returns not exists", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) { return agentsTeam(), nil },
			getFn: func(ctx context.Context, teamID int64, username string) (*clients.TeamMember, error) {
				return nil, fmt.Errorf("API request failed with status 404: not found")
			},
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		meta.SetExternalName(cr, "acme/agents/alice")
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.False(t, obs.ResourceExists)
	})

	t.Run("existing member is up to date", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) { return agentsTeam(), nil },
			getFn: func(ctx context.Context, teamID int64, username string) (*clients.TeamMember, error) {
				return &clients.TeamMember{Username: "alice", FullName: "Alice A", Email: "alice@example.com"}, nil
			},
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		meta.SetExternalName(cr, "acme/agents/alice")
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, obs.ResourceExists)
		assert.True(t, obs.ResourceUpToDate)
		assert.Equal(t, int64(50), *cr.Status.AtProvider.TeamID)
	})

	t.Run("team resolved from spec when external name is empty", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) { return agentsTeam(), nil },
			getFn: func(ctx context.Context, teamID int64, username string) (*clients.TeamMember, error) {
				return nil, fmt.Errorf("API request failed with status 404: not found")
			},
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		cr.Spec.ForProvider = v2.TeamMemberParameters{Organization: "acme", Team: "agents", Username: "alice"}
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.False(t, obs.ResourceExists)
	})

	t.Run("adoption sets external name when membership already exists", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) { return agentsTeam(), nil },
			getFn: func(ctx context.Context, teamID int64, username string) (*clients.TeamMember, error) {
				return &clients.TeamMember{Username: "alice"}, nil
			},
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		cr.Spec.ForProvider = v2.TeamMemberParameters{Organization: "acme", Team: "agents", Username: "alice"}
		obs, err := ec.Observe(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, obs.ResourceExists)
		assert.Equal(t, "acme/agents/alice", meta.GetExternalName(cr))
	})
}

func TestCreate(t *testing.T) {
	t.Run("adds the member and sets external name", func(t *testing.T) {
		var added bool
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) { return agentsTeam(), nil },
			addFn: func(ctx context.Context, teamID int64, username string) error {
				assert.Equal(t, int64(50), teamID)
				assert.Equal(t, "alice", username)
				added = true
				return nil
			},
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		cr.Spec.ForProvider = v2.TeamMemberParameters{Organization: "acme", Team: "agents", Username: "alice"}
		_, err := ec.Create(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, added)
		assert.Equal(t, "acme/agents/alice", meta.GetExternalName(cr))
	})

	t.Run("unknown team fails", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) { return nil, nil },
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		cr.Spec.ForProvider = v2.TeamMemberParameters{Organization: "acme", Team: "agents", Username: "alice"}
		_, err := ec.Create(context.Background(), cr)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "agents")
	})
}

func TestDelete(t *testing.T) {
	t.Run("missing member is success", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) { return agentsTeam(), nil },
			getFn: func(ctx context.Context, teamID int64, username string) (*clients.TeamMember, error) {
				return nil, fmt.Errorf("API request failed with status 404: not found")
			},
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		meta.SetExternalName(cr, "acme/agents/alice")
		_, err := ec.Delete(context.Background(), cr)
		require.NoError(t, err)
	})

	t.Run("existing member is removed", func(t *testing.T) {
		var removed bool
		ec := &externalClient{client: &mockTeamMemberClient{
			listTeamsFn: func(ctx context.Context, org string) ([]*clients.Team, error) { return agentsTeam(), nil },
			getFn: func(ctx context.Context, teamID int64, username string) (*clients.TeamMember, error) {
				return &clients.TeamMember{Username: "alice"}, nil
			},
			removeFn: func(ctx context.Context, teamID int64, username string) error {
				assert.Equal(t, int64(50), teamID)
				removed = true
				return nil
			},
		}}
		cr := &v2.TeamMember{ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "tm"}}
		meta.SetExternalName(cr, "acme/agents/alice")
		_, err := ec.Delete(context.Background(), cr)
		require.NoError(t, err)
		assert.True(t, removed)
	})
}

func TestList(t *testing.T) {
	ctx := context.Background()

	t.Run("requires an organization scope", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{}}
		pc := &v1beta1.ProviderConfig{}

		_, err := ec.List(ctx, pc, nil, "")
		require.ErrorIs(t, err, resource.ErrScopeRequired)
	})

	t.Run("lists members of the scoped organization's teams", func(t *testing.T) {
		srv := twinServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.URL.Path == "/api/v1/orgs/acme/teams":
				_, _ = fmt.Fprint(w, `[{"id":50,"name":"agents"}]`)
			case r.URL.Path == "/api/v1/teams/50/members":
				_, _ = fmt.Fprint(w, `[{"login":"alice"},{"login":"bob"}]`)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
		kube, pc := testutil.DiscoveryKube(t, srv.URL)
		ec := &externalClient{client: &mockTeamMemberClient{}, kube: kube}

		result, err := ec.List(ctx, pc, resource.ExternalListScope{"organization": "acme"}, "")
		require.NoError(t, err)
		names := []string{}
		for _, item := range result.Items {
			names = append(names, item.ExternalName)
		}
		assert.ElementsMatch(t, []string{"acme/agents/alice", "acme/agents/bob"}, names)
	})

	t.Run("rejects non-Gitea ProviderConfig", func(t *testing.T) {
		ec := &externalClient{client: &mockTeamMemberClient{}}

		var pc resource.ProviderConfig

		_, err := ec.List(ctx, pc, resource.ExternalListScope{"organization": "acme"}, "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not a Gitea ProviderConfig")
	})
}

func twinServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "token test-token", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}
