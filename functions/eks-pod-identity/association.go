package main

import (
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/resource"

	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
)

// association gives the role to the pods of a service account in an EKS
// cluster.
type association struct{}

func (association) Validate(in *input) error {
	var missing []string
	if in.region == nil {
		missing = append(missing, "spec.parameters.region")
	}
	if in.serviceAccount == nil {
		missing = append(missing, "spec.parameters.serviceAccount")
	}
	if len(missing) > 0 {
		return errors.Errorf("required but not set: %s", strings.Join(missing, ", "))
	}
	return nil
}

func (association) Build(in *input) (built, error) {
	forProvider := &eksv1beta1.PodIdentityAssociationSpecForProvider{
		Region:          in.region,
		ServiceAccount:  in.serviceAccount.Name,
		Namespace:       in.serviceAccount.Namespace,
		RoleArnSelector: &eksv1beta1.PodIdentityAssociationSpecForProviderRoleArnSelector{MatchControllerRef: ptr.To(true)},
	}
	if ptr.Deref(in.clusterName, "") != "" {
		forProvider.ClusterName = in.clusterName
	}
	// The XR's reference and selector have the fields of the model's, but are
	// types of their own.
	if !isEmpty(in.clusterNameRef) {
		if err := convertViaJSON(&forProvider.ClusterNameRef, in.clusterNameRef); err != nil {
			return built{}, errors.Wrap(err, "cannot convert spec.parameters.clusterNameRef")
		}
	}
	if !isEmpty(in.clusterNameSelector) {
		if err := convertViaJSON(&forProvider.ClusterNameSelector, in.clusterNameSelector); err != nil {
			return built{}, errors.Wrap(err, "cannot convert spec.parameters.clusterNameSelector")
		}
	}
	resources, err := toComposedResources(map[resource.Name]any{
		keyAssociation: &eksv1beta1.PodIdentityAssociation{
			APIVersion: ptr.To(eksv1beta1.PodIdentityAssociationAPIVersioneksAwsMUpboundIoV1Beta1),
			Kind:       ptr.To(eksv1beta1.PodIdentityAssociationKindPodIdentityAssociation),
			Spec: &eksv1beta1.PodIdentityAssociationSpec{
				ManagementPolicies: policies[eksv1beta1.PodIdentityAssociationSpecManagementPoliciesItem](in.parameters),
				ProviderConfigRef:  providerConfigRef[eksv1beta1.PodIdentityAssociationSpecProviderConfigRef](in.parameters),
				ForProvider:        forProvider,
			},
		},
	})
	return built{resources: resources}, err
}

// isEmpty reports whether v is missing or sets no field. A field set to false or
// to an empty map counts as set.
func isEmpty[T comparable](v *T) bool {
	var zero T
	return v == nil || *v == zero
}
