/*
Copyright 2026.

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

// Package v1alpha1 contains API Schema definitions for the core v1alpha1 API group.
// +kubebuilder:object:generate=true
// +groupName=core.platform.f3nr1r.io
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	// GroupVersion is group version used to register these objects.
	GroupVersion = schema.GroupVersion{Group: "core.platform.f3nr1r.io", Version: "v1alpha1"}

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme.
	//
	// It is the apimachinery builder, so this package depends on nothing but apimachinery:
	// controller-runtime's scheme.Builder is deprecated for API packages.
	SchemeBuilder = runtime.NewSchemeBuilder(addKnownTypes)

	// AddToScheme adds the types in this group-version to the given scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)

// addKnownTypes registers every kind of the group. A new root type (and its List) must be
// added here: nothing else registers it, and TestAddToSchemeRegistersEveryKind fails if it
// is forgotten.
func addKnownTypes(scheme *runtime.Scheme) error {
	scheme.AddKnownTypes(GroupVersion,
		&SecurityBaseline{}, &SecurityBaselineList{},
		&ClusterSecurityBaseline{}, &ClusterSecurityBaselineList{},
		&WorkloadPolicy{}, &WorkloadPolicyList{},
		&TelemetryProfile{}, &TelemetryProfileList{},
	)
	metav1.AddToGroupVersion(scheme, GroupVersion)
	return nil
}
