package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// parameters are the XR's spec.parameters, defaulted. A pointer is as the XR
// has it: nil is a field it doesn't set.
type parameters struct {
	providerConfigName string // empty: no reference, the provider's default
	managementPolicies []string

	inlinePolicy      *[]platformawsv1alpha1.PodIdentitySpecParametersInlinePolicyItem
	managedPolicyARNs *[]string

	region         *string
	serviceAccount *platformawsv1alpha1.PodIdentitySpecParametersServiceAccount

	// The cluster, named in any of three ways.
	clusterName         *string
	clusterNameRef      *platformawsv1alpha1.PodIdentitySpecParametersClusterNameRef
	clusterNameSelector *platformawsv1alpha1.PodIdentitySpecParametersClusterNameSelector
}

func parseParameters(xr *platformawsv1alpha1.PodIdentity) (*parameters, error) {
	if xr.Spec == nil || xr.Spec.Parameters == nil {
		return nil, errors.New("required but not set: spec.parameters")
	}
	in := xr.Spec.Parameters
	p := &parameters{
		providerConfigName:  ptr.Deref(in.ProviderConfigName, ""),
		inlinePolicy:        in.InlinePolicy,
		managedPolicyARNs:   in.ManagedPolicyArns,
		region:              in.Region,
		serviceAccount:      in.ServiceAccount,
		clusterName:         in.ClusterName,
		clusterNameRef:      in.ClusterNameRef,
		clusterNameSelector: in.ClusterNameSelector,
	}
	for _, m := range ptr.Deref(in.ManagementPolicies, nil) {
		p.managementPolicies = append(p.managementPolicies, string(m))
	}
	if len(p.managementPolicies) == 0 {
		p.managementPolicies = []string{"*"}
	}
	return p, nil
}

// policies converts the management policies to a model's enum type.
func policies[T ~string](p *parameters) *[]T {
	out := make([]T, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		out[i] = T(m)
	}
	return &out
}

// providerConfigRef refers to the XR's ProviderConfig, in the type of the model
// it is used in.
func providerConfigRef[T ~struct {
	Kind *string `json:"kind,omitempty"`
	Name *string `json:"name,omitempty"`
}](p *parameters) *T {
	if p.providerConfigName == "" {
		return nil
	}
	return &T{Kind: ptr.To("ProviderConfig"), Name: ptr.To(p.providerConfigName)}
}
