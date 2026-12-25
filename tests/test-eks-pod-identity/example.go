package main

import (
	"k8s.io/utils/ptr"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
	iamv1beta1 "dev.upbound.io/models/io/upbound/m/aws/iam/v1beta1"
)

const (
	exampleName          = "configuration-aws-eks-pod-identity"
	exampleManagedPolicy = "arn:aws:iam::aws:policy/AmazonEKS_CNI_Policy"
	exampleInlinePolicy  = `{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Action": [
                "kms:Decrypt",
                "kms:DescribeKey"
            ],
            "Effect": "Allow",
            "Resource": "*"
        }
    ]
}
`
	trustPolicy = `{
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
)

// exampleObservedAssociation renders the shipped example, with an association that already reports its cluster.
func exampleObservedAssociation() metav1alpha1.CompositionTest {
	test := compositionTest("example-observed-association",
		[]object{exampleObserved()},
		exampleComposite(), toObject(exampleRole()), toObject(exampleAssociation()),
	)
	test.Spec.XrPath = ptr.To("examples/podidentity/pod-identity-xr.yaml")
	return test
}

func exampleComposite() object {
	return object{
		"apiVersion": podIdentityAPIVersion,
		"kind":       podIdentityKind,
		"metadata":   object{"name": exampleName},
		"spec": object{
			// The role and the association, nothing else.
			"crossplane": object{"(length(resourceRefs))": 2},
			"parameters": object{
				"inlinePolicy":       []object{{"name": "default", "policy": exampleInlinePolicy}},
				"managedPolicyArns":  []string{exampleManagedPolicy},
				"providerConfigName": "default",
				"region":             "us-west-2",
				"serviceAccount":     object{"name": "my-controller", "namespace": "kube-system"},
			},
		},
		"status": object{
			"podIdentity": object{"clusterName": "observed-dynamic-cluster-name"}, // from exampleObserved
			// The renderer adds the Synced and Responsive conditions and stamps the wall-clock time, so only the Ready
			// condition is asserted, without its timestamp.
			"(conditions[?type == 'Ready'])": []object{{
				"message": "Unready resources: iamRole, podIdentityAssociation",
				"reason":  "Creating",
				"status":  "False",
				"type":    "Ready",
			}},
		},
	}
}

func exampleRole() iamv1beta1.Role {
	return iamv1beta1.Role{
		APIVersion: ptr.To(iamv1beta1.RoleAPIVersioniamAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(iamv1beta1.RoleKindRole),
		Metadata:   exampleMetadata(roleName),
		Spec: &iamv1beta1.RoleSpec{
			ManagementPolicies: &[]iamv1beta1.RoleSpecManagementPoliciesItem{"*"},
			ForProvider: &iamv1beta1.RoleSpecForProvider{
				AssumeRolePolicy: ptr.To(trustPolicy),
				InlinePolicy: &[]iamv1beta1.RoleSpecForProviderInlinePolicyItem{
					{Name: ptr.To("default"), Policy: ptr.To(exampleInlinePolicy)},
				},
				ManagedPolicyArns: &[]string{exampleManagedPolicy},
			},
			ProviderConfigRef: &iamv1beta1.RoleSpecProviderConfigRef{Kind: ptr.To("ProviderConfig"), Name: ptr.To("default")},
		},
	}
}

func exampleAssociation() eksv1beta1.PodIdentityAssociation {
	return eksv1beta1.PodIdentityAssociation{
		APIVersion: ptr.To(eksv1beta1.PodIdentityAssociationAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.PodIdentityAssociationKindPodIdentityAssociation),
		Metadata:   exampleMetadata(associationName),
		Spec: &eksv1beta1.PodIdentityAssociationSpec{
			ManagementPolicies: &[]eksv1beta1.PodIdentityAssociationSpecManagementPoliciesItem{"*"},
			ForProvider: &eksv1beta1.PodIdentityAssociationSpecForProvider{
				ClusterNameSelector: &eksv1beta1.PodIdentityAssociationSpecForProviderClusterNameSelector{
					MatchLabels: &map[string]string{compositeLabel: exampleName},
				},
				Namespace:       ptr.To("kube-system"),
				Region:          ptr.To("us-west-2"),
				RoleArnSelector: &eksv1beta1.PodIdentityAssociationSpecForProviderRoleArnSelector{MatchControllerRef: ptr.To(true)},
				ServiceAccount:  ptr.To("my-controller"),
			},
			ProviderConfigRef: &eksv1beta1.PodIdentityAssociationSpecProviderConfigRef{Kind: ptr.To("ProviderConfig"), Name: ptr.To("default")},
		},
	}
}

// exampleMetadata is the metadata of the resource composed under name. Its own name is Crossplane's to generate, so only
// the prefix is expected.
func exampleMetadata(name string) *metav1.ObjectMeta {
	return &metav1.ObjectMeta{
		Annotations:  &map[string]string{resourceNameAnnotation: name},
		GenerateName: ptr.To(exampleName + "-"),
		Labels:       &map[string]string{compositeLabel: exampleName},
	}
}

// exampleObserved is the association as the control plane has it. The renderer finds an observed resource by name in the
// XR's namespace; without both it is silently ignored.
func exampleObserved() object {
	return toObject(eksv1beta1.PodIdentityAssociation{
		APIVersion: ptr.To(eksv1beta1.PodIdentityAssociationAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.PodIdentityAssociationKindPodIdentityAssociation),
		Metadata: &metav1.ObjectMeta{
			Annotations:  &map[string]string{resourceNameAnnotation: associationName},
			GenerateName: ptr.To(exampleName + "-"),
			Name:         ptr.To(exampleName + "-podidentityassociation"),
			Namespace:    ptr.To("default"),
		},
		Spec: &eksv1beta1.PodIdentityAssociationSpec{
			ManagementPolicies: &[]eksv1beta1.PodIdentityAssociationSpecManagementPoliciesItem{"*"},
			ForProvider: &eksv1beta1.PodIdentityAssociationSpecForProvider{
				ClusterNameSelector: &eksv1beta1.PodIdentityAssociationSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				Region:              ptr.To("us-west-2"),
			},
		},
		Status: &eksv1beta1.PodIdentityAssociationStatus{
			AtProvider: &eksv1beta1.PodIdentityAssociationStatusAtProvider{ClusterName: ptr.To("observed-dynamic-cluster-name")},
		},
	})
}
