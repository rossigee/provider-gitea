# TeamMember

**API Version**: `teammember.gitea.m.crossplane.io/v2`

Manages membership of a user in an organization team. Adding a user to a team also adds
them to the organization if they are not a member yet (Gitea does both in one call), so
this is the only membership primitive Gitea supports through its API.

## Spec

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `forProvider.team` | string | yes | Team name within the organization |
| `forProvider.organization` | string | yes | Organization that owns the team |
| `forProvider.username` | string | yes | User to add to the team |

The external name is `org/team/username`. Team membership is resolved by team name,
so the team must exist before this resource can sync (manage it with the `Team` resource).

## Example

```yaml
apiVersion: teammember.gitea.m.crossplane.io/v2
kind: TeamMember
metadata:
  name: agents-alice
spec:
  forProvider:
    organization: my-org
    team: agents
    username: alice
  providerConfigRef:
    name: default
```

## Behavior

- **Create**: Resolves the team by organization and name, then `PUT /teams/{id}/members/{username}` (adds the user to the org if needed). Fails if the team does not exist.
- **Observe**: `GET /teams/{id}/members/{username}`; the team is resolved by name on every reconcile. If the membership already exists and the external name is unset, Observe adopts it as `org/team/username`.
- **Update**: no-op — membership is binary and fully described by the spec.
- **Delete**: `DELETE /teams/{id}/members/{username}`; missing team or membership is success.

Note: removing a team member may also remove the org membership when the user has no
other team in that organization (Gitea behavior).

## Status Fields

- `status.atProvider.teamId` — numeric ID of the team the membership is in
- `status.atProvider.fullName` — full name of the member user, if any
- `status.atProvider.email` — email address of the member user, if any
