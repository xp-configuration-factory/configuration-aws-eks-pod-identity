package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	iamv1beta1 "dev.upbound.io/models/io/upbound/m/aws/iam/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// trustPolicy lets EKS Pod Identity assume the role for a pod. Another string,
// even one that differs only in white space, is an update of every existing role.
const trustPolicy = `{
    "Version":"2012-10-17",
    "Statement":[
        {
        "Sid":"AllowEksAuthToAssumeRoleForPodIdentity",
        "Effect":"Allow",
        "Principal":{
            "Service":"pods.eks.amazonaws.com"
        },
        "Action":[
            "sts:AssumeRole",
            "sts:TagSession"
        ]
        }
    ]
}`

// role is the IAM role that the pods of the service account get.
type role struct{ noValidate }

func (role) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyRole: &iamv1beta1.Role{
			APIVersion: ptr.To(iamv1beta1.RoleAPIVersioniamAwsMUpboundIoV1Beta1),
			Kind:       ptr.To(iamv1beta1.RoleKindRole),
			Spec: &iamv1beta1.RoleSpec{
				ManagementPolicies: policies[iamv1beta1.RoleSpecManagementPoliciesItem](in.parameters),
				ProviderConfigRef:  providerConfigRef[iamv1beta1.RoleSpecProviderConfigRef](in.parameters),
				ForProvider: &iamv1beta1.RoleSpecForProvider{
					AssumeRolePolicy: ptr.To(trustPolicy),
					// An empty list removes every policy from the role, a
					// missing one leaves them alone.
					InlinePolicy:      inlinePolicies(in.inlinePolicy),
					ManagedPolicyArns: in.managedPolicyARNs,
				},
			},
		},
	})
	return built{resources: resources}, err
}

// inlinePolicies are the XR's inline policies in the type of the Role's model.
func inlinePolicies(in *[]platformawsv1alpha1.PodIdentitySpecParametersInlinePolicyItem) *[]iamv1beta1.RoleSpecForProviderInlinePolicyItem {
	if in == nil {
		return nil
	}
	out := make([]iamv1beta1.RoleSpecForProviderInlinePolicyItem, len(*in))
	for i, p := range *in {
		out[i] = iamv1beta1.RoleSpecForProviderInlinePolicyItem(p)
	}
	return &out
}
