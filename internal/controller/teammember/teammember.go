// Copyright 2024 The Crossplane Authors.
// SPDX-License-Identifier: Apache-2.0

package teammember

import (
	"context"
	"fmt"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	v2 "github.com/rossigee/provider-gitea/apis/teammember/v2"
	v1beta1 "github.com/rossigee/provider-gitea/apis/v1beta1"

	"github.com/rossigee/provider-gitea/internal/clients"
	"github.com/rossigee/provider-gitea/internal/discovery"
	"github.com/rossigee/provider-gitea/internal/tracing"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	errNotTeamMember     = "managed resource is not a TeamMember custom resource"
	errGetTeamMember     = "failed to get team member"
	errResolveTeam       = "failed to resolve team"
	errAddTeamMember     = "failed to add team member"
	errDeleteTeamMember  = "failed to remove team member"
	errGetProviderConfig = "failed to get provider config"
)

// A connector is expected to produce an ExternalClient when its Connect method is called.
type connector struct {
	kube client.Client
}

// Connect returns an ExternalClient by:
// 1. Getting the provider config
// 2. Creating a Gitea API client
// 3. Returning an external client wrapping the API client
func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v2.TeamMember)
	if !ok {
		return nil, errors.New(errNotTeamMember)
	}

	// Get provider config reference from spec
	pcRef := cr.Spec.ProviderConfigReference
	if pcRef == nil {
		return nil, errors.New("providerConfigRef is required")
	}

	var pc v1beta1.ProviderConfig
	if err := c.kube.Get(ctx, client.ObjectKey{
		Namespace: cr.GetNamespace(),
		Name:      pcRef.Name,
	}, &pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	conn, err := clients.NewClient(ctx, &pc, c.kube)
	if err != nil {
		return nil, err
	}

	return &externalClient{client: conn, kube: c.kube}, nil
}

// An ExternalClient observes, then either creates, updates, or deletes an
// external resource to ensure it matches the managed resource's desired state.
type externalClient struct {
	client clients.Client
	kube   client.Client
}

// Compile-time check that externalClient implements the discovery interface
// consumed by Crossplane's resource-discovery controller (DiscoveryReport).
var _ resource.ExternalLister = (*externalClient)(nil)
var _ resource.ExternalScopeLister = (*externalClient)(nil)

// List enumerates external team members for discovery. Each entry is scoped to
// an organization; the page token addresses the organization page.
func (e *externalClient) List(ctx context.Context, pc resource.ProviderConfig, scope resource.ExternalListScope, _ string) (resource.ExternalListResult, error) {
	org, err := discovery.ValueFromScope(scope, "organization")
	if err != nil {
		return resource.ExternalListResult{}, err
	}

	conn, err := discovery.NewClient(ctx, e.kube, pc)
	if err != nil {
		return resource.ExternalListResult{}, err
	}

	teams, err := conn.ListOrganizationTeams(ctx, org)
	if err != nil {
		return resource.ExternalListResult{}, errors.Wrapf(err, "failed to list teams for organization %q", org)
	}

	var items []resource.ExternalListItem
	for _, t := range teams {
		if t == nil {
			continue
		}
		members, err := conn.ListTeamMembers(ctx, t.ID)
		if err != nil {
			return resource.ExternalListResult{}, errors.Wrapf(err, "failed to list members of team %q (id %d)", t.Name, t.ID)
		}
		for _, m := range members {
			if m == nil || m.Username == "" {
				continue
			}
			items = append(items, resource.ExternalListItem{
				ExternalName: fmt.Sprintf("%s/%s/%s", org, t.Name, m.Username),
				Scope:        resource.ExternalListScope{"organization": org},
			})
		}
	}

	return resource.ExternalListResult{Items: items}, nil
}

// ListScopes enumerates organizations as the scopes of team member discovery
// (crossplane.io ExternalScopeLister).
func (e *externalClient) ListScopes(ctx context.Context, pc resource.ProviderConfig, parent resource.ExternalListScope, pageToken string) (resource.ExternalScopeListResult, error) {
	return discovery.ListOrganizationScopes(ctx, e.kube, pc, "organization", parent, pageToken)
}

// parseExternalName splits an "org/team/username" external name.
func parseExternalName(externalID string) (org, team, username string, err error) {
	parts := strings.Split(externalID, "/")
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("invalid external-id format %q, expected org/team/username", externalID)
	}
	return parts[0], parts[1], parts[2], nil
}

// resolveTeam finds the ID of a team by organization and name.
func (e *externalClient) resolveTeam(ctx context.Context, org, name string) (*clients.Team, error) {
	teams, err := e.client.ListOrganizationTeams(ctx, org)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to list teams for organization %q", org)
	}
	for _, t := range teams {
		if t != nil && t.Name == name {
			return t, nil
		}
	}
	return nil, nil
}

func (e *externalClient) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	_, span := tracing.StartSpan(ctx, "teammember.observe",
		tracing.SpanAttrs("teammember", tracing.ResourceName(mg), "observe")...)
	defer span.End()

	cr, ok := mg.(*v2.TeamMember)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotTeamMember)
	}

	externalID := meta.GetExternalName(cr)
	if externalID == "" {
		// Not created yet: derive intent from spec so Create can proceed.
		if cr.Spec.ForProvider.Organization == "" || cr.Spec.ForProvider.Team == "" || cr.Spec.ForProvider.Username == "" {
			return managed.ExternalObservation{ResourceExists: false}, nil
		}
		externalID = fmt.Sprintf("%s/%s/%s", cr.Spec.ForProvider.Organization, cr.Spec.ForProvider.Team, cr.Spec.ForProvider.Username)
	}

	org, teamName, username, err := parseExternalName(externalID)
	if err != nil {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	team, err := e.resolveTeam(ctx, org, teamName)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errResolveTeam)
	}
	if team == nil {
		// The team does not exist, so the member does not exist.
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	member, err := e.client.GetTeamMember(ctx, team.ID, username)
	if err != nil {
		if clients.IsNotFound(err) {
			return managed.ExternalObservation{ResourceExists: false}, nil
		}
		return managed.ExternalObservation{}, errors.Wrap(err, errGetTeamMember)
	}

	// Persist the external name on adoption (Observe found an existing membership
	// before Create ran) so Delete can target the same org/team/username.
	if meta.GetExternalName(cr) == "" {
		meta.SetExternalName(cr, externalID)
	}

	// Update observed state
	cr.Status.AtProvider = v2.TeamMemberObservation{
		TeamID:   &team.ID,
		FullName: optionalString(member.FullName),
		Email:    optionalString(member.Email),
	}

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: true,
	}, nil
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (e *externalClient) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	_, span := tracing.StartSpan(ctx, "teammember.create",
		tracing.SpanAttrs("teammember", tracing.ResourceName(mg), "create")...)
	defer span.End()

	cr, ok := mg.(*v2.TeamMember)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotTeamMember)
	}

	fp := cr.Spec.ForProvider

	team, err := e.resolveTeam(ctx, fp.Organization, fp.Team)
	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errResolveTeam)
	}
	if team == nil {
		return managed.ExternalCreation{}, errors.Errorf("team %q not found in organization %q", fp.Team, fp.Organization)
	}

	// Adding the member also adds org membership if missing (Gitea does both).
	if err := e.client.AddTeamMember(ctx, team.ID, fp.Username); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errAddTeamMember)
	}

	meta.SetExternalName(cr, fmt.Sprintf("%s/%s/%s", fp.Organization, fp.Team, fp.Username))

	return managed.ExternalCreation{}, nil
}

func (e *externalClient) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	_, span := tracing.StartSpan(ctx, "teammember.update",
		tracing.SpanAttrs("teammember", tracing.ResourceName(mg), "update")...)
	defer span.End()

	// Nothing to update: membership is binary and fully described by the spec.
	return managed.ExternalUpdate{}, nil
}

func (e *externalClient) Delete(ctx context.Context, mg resource.Managed) (managed.ExternalDelete, error) {
	_, span := tracing.StartSpan(ctx, "teammember.delete",
		tracing.SpanAttrs("teammember", tracing.ResourceName(mg), "delete")...)
	defer span.End()

	cr, ok := mg.(*v2.TeamMember)
	if !ok {
		return managed.ExternalDelete{}, errors.New(errNotTeamMember)
	}

	externalID := meta.GetExternalName(cr)
	if externalID == "" {
		return managed.ExternalDelete{}, nil
	}

	org, teamName, username, err := parseExternalName(externalID)
	if err != nil {
		return managed.ExternalDelete{}, nil
	}

	team, err := e.resolveTeam(ctx, org, teamName)
	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, errResolveTeam)
	}
	if team == nil {
		// Team is gone, so the membership is gone with it.
		return managed.ExternalDelete{}, nil
	}

	// Tolerate an already-removed membership.
	if _, err := e.client.GetTeamMember(ctx, team.ID, username); err != nil {
		if clients.IsNotFound(err) {
			return managed.ExternalDelete{}, nil
		}
		return managed.ExternalDelete{}, errors.Wrap(err, errGetTeamMember)
	}
	if err := e.client.RemoveTeamMember(ctx, team.ID, username); err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, errDeleteTeamMember)
	}
	return managed.ExternalDelete{}, nil
}

func (e *externalClient) Disconnect(ctx context.Context) error {
	// No cleanup needed for HTTP client
	return nil
}

func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v2.TeamMemberKind)

	opts := []managed.ReconcilerOption{
		managed.WithExternalConnector(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorder(name))),
		managed.WithPollInterval(o.PollInterval),
	}

	if o.Features != nil && o.Features.Enabled(feature.EnableBetaManagementPolicies) {
		opts = append(opts, managed.WithManagementPolicies())
	}

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v2.TeamMemberGroupVersionKind),
		opts...,
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		For(&v2.TeamMember{}).
		Complete(r)
}
