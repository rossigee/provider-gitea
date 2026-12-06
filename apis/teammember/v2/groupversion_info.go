// Copyright 2024 The Crossplane Authors.
// SPDX-License-Identifier: Apache-2.0

// Package v2 contains the v2 API of teammember
// +kubebuilder:object:generate=true
// +groupName=teammember.gitea.m.crossplane.io
// +versionName=v2
package v2

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Package type metadata.
const (
	Group   = "teammember.gitea.m.crossplane.io"
	Version = "v2"
)

var (
	// SchemeGroupVersion is group version used to register these objects
	SchemeGroupVersion = schema.GroupVersion{Group: Group, Version: Version}

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme
	SchemeBuilder = runtime.NewSchemeBuilder(addKnownTypes)
)

func addKnownTypes(s *runtime.Scheme) error {
	s.AddKnownTypes(SchemeGroupVersion,
		&TeamMember{},
		&TeamMemberList{},
	)
	metav1.AddToGroupVersion(s, SchemeGroupVersion)
	return nil
}
