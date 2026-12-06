/*
Copyright 2024 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	"http://www.apache.org/licenses/LICENSE-2.0"

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v2

import (
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TeamMemberParameters defines the desired state of TeamMember
type TeamMemberParameters struct {
	// Team is the name of the team to manage membership of
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Team string `json:"team"`

	// Organization is the organization that owns the team
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Organization string `json:"organization"`

	// Username of the user to add to the team
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Username string `json:"username"`

	// V2 Enhancement: Connection reference for multi-tenant support
	// ConnectionRef specifies the Gitea connection to use
	ConnectionRef *xpv1.Reference `json:"connectionRef,omitempty"`

	// V2 Enhancement: Namespace-scoped provider config
	// ProviderConfigRef references a ProviderConfig resource in the same namespace
	ProviderConfigRef *xpv1.Reference `json:"providerConfigRef,omitempty"`
}

type TeamMemberObservation struct {
	// TeamID is the numeric ID of the team the membership is in
	TeamID *int64 `json:"teamId,omitempty"`

	// FullName is the full name of the member user, if any
	FullName *string `json:"fullName,omitempty"`

	// Email is the email address of the member user, if any
	Email *string `json:"email,omitempty"`
}

// TeamMemberSpec defines the desired state of TeamMember
type TeamMemberSpec struct {
	xpv1.ManagedResourceSpec `json:",inline"`
	ForProvider              TeamMemberParameters `json:"forProvider"`
}

// TeamMemberStatus defines the observed state of TeamMember
type TeamMemberStatus struct {
	xpv1.ManagedResourceStatus `json:",inline"`
	AtProvider                 TeamMemberObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,gitea},shortName=tm
// +kubebuilder:printcolumn:name="TEAM",type="string",JSONPath=".spec.forProvider.team"
// +kubebuilder:printcolumn:name="ORG",type="string",JSONPath=".spec.forProvider.organization"
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"

// TeamMember is the Schema for the teammembers API v2 (namespaced)
type TeamMember struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TeamMemberSpec   `json:"spec,omitempty"`
	Status TeamMemberStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// TeamMemberList contains a list of TeamMember
type TeamMemberList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TeamMember `json:"items"`
}

// GetCondition returns the condition for the given ConditionType if it exists, otherwise returns nil.
func (r *TeamMember) GetCondition(ct xpv1.ConditionType) xpv1.Condition {
	return r.Status.GetCondition(ct)
}

// SetConditions sets the supplied conditions, replacing any existing conditions of the same type.
func (r *TeamMember) SetConditions(c ...xpv1.Condition) {
	r.Status.SetConditions(c...)
}
