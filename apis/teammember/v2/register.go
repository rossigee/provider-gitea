/*
Copyright 2024 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	"http://www.apache.org/licenses/LICENSE-2.0"
*/

package v2

import (
	"reflect"

	"k8s.io/apimachinery/pkg/runtime/schema"
)

// TeamMember type metadata.
var (
	TeamMemberKind             = reflect.TypeOf(TeamMember{}).Name()
	TeamMemberGroupKind        = schema.GroupKind{Group: Group, Kind: TeamMemberKind}
	TeamMemberKindAPIVersion   = TeamMemberKind + "." + SchemeGroupVersion.String()
	TeamMemberGroupVersionKind = SchemeGroupVersion.WithKind(TeamMemberKind)
)
