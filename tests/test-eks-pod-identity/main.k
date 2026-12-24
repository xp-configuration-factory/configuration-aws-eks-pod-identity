import models.io.upbound.awsm.eks.v1beta1 as eksv1beta1
import models.io.upbound.awsm.iam.v1beta1 as iamv1beta1
import models.io.upbound.dev.meta.v1alpha1 as metav1alpha1

# Except in the test of the example, the expectations are plain maps, not the
# typed models: a model adds its own defaults to what is expected, and can't
# carry an expression key.
# "(sort(keys(@)))" lists every key an object has, so a field that must not be
# rendered turns the test red.

_podIdentity = lambda name: str, namespace: str, parameters: any -> any {
    {
        apiVersion = "aws.platform.upbound.io/v1alpha1"
        kind = "PodIdentity"
        metadata = {
            name = name
            namespace = namespace
        }
        spec.parameters = parameters
    }
}

_role = lambda spec: any -> any {
    {
        apiVersion = "iam.aws.m.upbound.io/v1beta1"
        kind = "Role"
        metadata.annotations = {
            "crossplane.io/composition-resource-name" = "iamRole"
        }
        spec = spec
    }
}

_association = lambda spec: any -> any {
    {
        apiVersion = "eks.aws.m.upbound.io/v1beta1"
        kind = "PodIdentityAssociation"
        metadata.annotations = {
            "crossplane.io/composition-resource-name" = "podIdentityAssociation"
        }
        spec = spec
    }
}

# The external name belongs to the provider. The key stands beside the
# annotations: inside them it would turn off the match on the resource name.
_noExternalName = {
    metadata: {
        "(annotations.\"crossplane.io/external-name\" == null)" = True
    }
}

# The prefix of the name that Crossplane gives a resource the function leaves
# unnamed. A resource that the function names has no generateName.
_namedAfter = lambda xr: str -> any {
    {
        metadata: {
            generateName = "${xr}-"
        }
    }
}

_test = lambda name: str, xr: any, observed: [any], expected: [any] -> any {
    metav1alpha1.CompositionTest{
        metadata.name: name
        spec = {
            compositionPath: "apis/podidentities/composition.yaml"
            xrdPath: "apis/podidentities/definition.yaml"
            xr: xr
            observedResources: observed
            assertResources: expected
            timeoutSeconds: 60
            validate: False
        }
    }
}

_providerConfigRef = lambda name: str -> any {
    {
        kind = "ProviderConfig"
        name = name
    }
}

_minimalXR = _podIdentity("minimal", "default", {
    region = "us-east-2"
    clusterName = "named-cluster"
    serviceAccount = {
        name = "minimal-sa"
        namespace = "minimal-sa-namespace"
    }
})

# What finds the minimal XR in the render, without its input.
_minimalComposite = {
    apiVersion = _minimalXR.apiVersion
    kind = _minimalXR.kind
    metadata = _minimalXR.metadata
}

# The minimal XR with another name and another way to name its cluster.
_clusterXR = lambda name: str, cluster: any -> any {
    _podIdentity(name, "default", {
        region = "us-east-2"
        serviceAccount = {
            name = "minimal-sa"
            namespace = "minimal-sa-namespace"
        }
        **cluster
    })
}

_items = [
    metav1alpha1.CompositionTest{
        metadata.name: "example-observed-association"
        spec= {
            assertResources: [
                # A plain map, not the typed model: its status can't carry the
                # expression key below. The renderer adds the Synced and
                # Responsive conditions and stamps the wall-clock time, so only
                # the Ready condition is asserted, without its timestamp.
                {
                    apiVersion = "aws.platform.upbound.io/v1alpha1"
                    kind = "PodIdentity"
                    metadata = {
                        name = "configuration-aws-eks-pod-identity"
                    }
                    spec = {
                        crossplane = {
                            # The role and the association, nothing else.
                            "(length(resourceRefs))" = 2
                        }
                        parameters = {
                            inlinePolicy = [
                                {
                                    name = "default"
                                    policy = r"""{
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
"""
                                }
                            ]
                            managedPolicyArns = [
                                "arn:aws:iam::aws:policy/AmazonEKS_CNI_Policy"
                            ]
                            providerConfigName = "default"
                            region = "us-west-2"
                            serviceAccount = {
                                name = "my-controller"
                                namespace = "kube-system"
                            }
                        }
                    }
                    status = {
                        podIdentity = {
                            clusterName = "observed-dynamic-cluster-name" # see observedResources setup below
                        }
                        "(conditions[?type == 'Ready'])" = [
                            {
                                message = "Unready resources: iamRole, podIdentityAssociation"
                                reason = "Creating"
                                status = "False"
                                $type = "Ready"
                            }
                        ]
                    }
                }
                iamv1beta1.Role{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "iamRole"
                        }
                        generateName = "configuration-aws-eks-pod-identity-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-eks-pod-identity"
                        }
                    }
                    spec = {
                        managementPolicies = ["*"]
                        forProvider = {
                            assumeRolePolicy = r"""{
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
}"""
                            inlinePolicy = [
                                {
                                    name = "default"
                                    policy = r"""{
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
"""
                                }
                            ]
                            managedPolicyArns = [
                                "arn:aws:iam::aws:policy/AmazonEKS_CNI_Policy"
                            ]
                        }
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                eksv1beta1.PodIdentityAssociation{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "podIdentityAssociation"
                        }
                        generateName = "configuration-aws-eks-pod-identity-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-eks-pod-identity"
                        }
                    }
                    spec = {
                        managementPolicies = ["*"]
                        forProvider = {
                            clusterNameSelector = {
                                matchLabels = {
                                    "crossplane.io/composite" = "configuration-aws-eks-pod-identity"
                                }
                            }
                            namespace = "kube-system"
                            region = "us-west-2"
                            roleArnSelector = {
                                matchControllerRef = True
                            }
                            serviceAccount = "my-controller"
                        }
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
            ]
            compositionPath: "apis/podidentities/composition.yaml"
            xrPath: "examples/podidentity/pod-identity-xr.yaml"
            xrdPath: "apis/podidentities/definition.yaml"
            timeoutSeconds: 60
            # The renderer finds an observed resource by name in the XR's
            # namespace; without both it is silently ignored.
            observedResources= [
                eksv1beta1.PodIdentityAssociation{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "podIdentityAssociation"
                        }
                        generateName = "configuration-aws-eks-pod-identity-"
                        name = "configuration-aws-eks-pod-identity-podidentityassociation"
                        namespace = "default"
                    }
                    spec = {
                        forProvider = {
                            clusterNameSelector = {
                                matchControllerRef: True
                            }
                            region = "us-west-2"
                        }
                    }
                    status = {
                        atProvider = {
                            clusterName: "observed-dynamic-cluster-name"
                        }
                    }
                }
            ]
            validate: False
        }
    }

    # Only what the function needs, nothing observed.
    _test("minimal", _minimalXR, [], [
        _minimalComposite | {
            spec.crossplane = {
                "(length(resourceRefs))" = 2
            }
            status = {
                podIdentity = {
                    clusterName = None
                    roleArn = None
                }
            }
        }
        _role({
            "(sort(keys(@)))" = ["forProvider", "managementPolicies", "providerConfigRef"]
            managementPolicies = ["*"]
            providerConfigRef = _providerConfigRef("default")
            forProvider = {
                # No inlinePolicy and no managedPolicyArns: an empty list would
                # remove the policies that are on the role.
                "(sort(keys(@)))" = ["assumeRolePolicy"]
            }
        }) | _noExternalName
        _association({
            "(sort(keys(@)))" = ["forProvider", "managementPolicies", "providerConfigRef"]
            managementPolicies = ["*"]
            providerConfigRef = _providerConfigRef("default")
            forProvider = {
                "(sort(keys(@)))" = ["clusterName", "namespace", "region", "roleArnSelector", "serviceAccount"]
                clusterName = "named-cluster"
                namespace = "minimal-sa-namespace"
                region = "us-east-2"
                roleArnSelector = {
                    "(sort(keys(@)))" = ["matchControllerRef"]
                    matchControllerRef = True
                }
                serviceAccount = "minimal-sa"
            }
        }) | _noExternalName
    ])

    _test("cluster-name-ref", _clusterXR("cluster-name-ref", {
        clusterNameRef = {
            name = "referenced-cluster"
            policy = {
                resolution = "Optional"
                resolve = "Always"
            }
        }
    }), [], [
        _association({
            forProvider = {
                "(sort(keys(@)))" = ["clusterNameRef", "namespace", "region", "roleArnSelector", "serviceAccount"]
                clusterNameRef = {
                    name = "referenced-cluster"
                    policy = {
                        resolution = "Optional"
                        resolve = "Always"
                    }
                }
            }
        })
    ])

    _test("cluster-name-selector", _clusterXR("cluster-name-selector", {
        clusterNameSelector = {
            matchControllerRef = False
            matchLabels = {
                "example.org/cluster" = "selected"
                "example.org/stage" = "test"
            }
            policy = {
                resolution = "Optional"
                resolve = "IfNotPresent"
            }
        }
    }), [], [
        _association({
            forProvider = {
                "(sort(keys(@)))" = ["clusterNameSelector", "namespace", "region", "roleArnSelector", "serviceAccount"]
                clusterNameSelector = {
                    matchControllerRef = False
                    matchLabels = {
                        "example.org/cluster" = "selected"
                        "example.org/stage" = "test"
                    }
                    policy = {
                        resolution = "Optional"
                        resolve = "IfNotPresent"
                    }
                }
            }
        })
    ])

    # The function doesn't choose between them, and adds nothing to what the XR
    # leaves out of the reference and the selector.
    _test("cluster-named-three-ways", _clusterXR("cluster-named-three-ways", {
        clusterName = "named-cluster"
        clusterNameRef = {
            name = "referenced-cluster"
        }
        clusterNameSelector = {
            matchLabels = {
                "example.org/cluster" = "selected"
            }
        }
    }), [], [
        _association({
            forProvider = {
                clusterName = "named-cluster"
                clusterNameRef = {
                    "(sort(keys(@)))" = ["name"]
                    name = "referenced-cluster"
                }
                clusterNameSelector = {
                    "(sort(keys(@)))" = ["matchLabels"]
                    matchLabels = {
                        "(length(keys(@)))" = 1
                        "example.org/cluster" = "selected"
                    }
                }
            }
        })
    ])

    # Every value differs from the default, from the example's and from the
    # other values.
    _test("every-parameter", _podIdentity("other-identity", "other-namespace", {
        region = "eu-central-1"
        clusterName = "other-cluster"
        managementPolicies = ["Observe"]
        providerConfigName = "other"
        serviceAccount = {
            name = "other-sa"
            namespace = "other-sa-namespace"
        }
        inlinePolicy = [
            {
                name = "write"
                policy = r"""{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:PutObject","Resource":"*"}]}"""
            }
            {
                name = "read"
                policy = r"""{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:GetObject","Resource":"*"}]}"""
            }
        ]
        managedPolicyArns = [
            "arn:aws:iam::aws:policy/ReadOnlyAccess"
            "arn:aws:iam::123456789012:policy/another"
        ]
    }), [], [
        _role({
            managementPolicies = ["Observe"]
            providerConfigRef = _providerConfigRef("other")
            forProvider = {
                # In the XR's order.
                inlinePolicy = [
                    {
                        name = "write"
                        policy = r"""{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:PutObject","Resource":"*"}]}"""
                    }
                    {
                        name = "read"
                        policy = r"""{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:GetObject","Resource":"*"}]}"""
                    }
                ]
                managedPolicyArns = [
                    "arn:aws:iam::aws:policy/ReadOnlyAccess"
                    "arn:aws:iam::123456789012:policy/another"
                ]
            }
        }) | _namedAfter("other-identity")
        _association({
            managementPolicies = ["Observe"]
            providerConfigRef = _providerConfigRef("other")
            forProvider = {
                clusterName = "other-cluster"
                namespace = "other-sa-namespace"
                region = "eu-central-1"
                serviceAccount = "other-sa"
            }
        }) | _namedAfter("other-identity")
    ])

    # An empty value isn't always a missing one: empty policy lists tell the
    # provider to remove every policy from the role.
    _test("empty-values", _podIdentity("empty-values", "default", {
        region = ""
        clusterName = ""
        clusterNameSelector = {}
        managementPolicies = []
        providerConfigName = ""
        serviceAccount = {
            name = "minimal-sa"
            namespace = "minimal-sa-namespace"
        }
        inlinePolicy = []
        managedPolicyArns = []
    }), [], [
        _role({
            # No providerConfigRef.
            "(sort(keys(@)))" = ["forProvider", "managementPolicies"]
            managementPolicies = ["*"]
            forProvider = {
                inlinePolicy = []
                managedPolicyArns = []
            }
        })
        _association({
            "(sort(keys(@)))" = ["forProvider", "managementPolicies"]
            managementPolicies = ["*"]
            forProvider = {
                # No clusterName and no clusterNameSelector.
                "(sort(keys(@)))" = ["namespace", "region", "roleArnSelector", "serviceAccount"]
                region = ""
            }
        })
    ])

    # Each status field comes from its own resource.
    _test("status-from-observed", _minimalXR, [
        _role({}) | {
            metadata: {
                name = "observed-role"
                namespace = "default"
            }
            status.atProvider.arn = "arn:aws:iam::123456789012:role/observed-role"
        }
        _association({}) | {
            metadata: {
                name = "observed-association"
                namespace = "default"
            }
            status.atProvider = {
                clusterName = "observed-cluster"
                roleArn = "arn:aws:iam::123456789012:role/of-the-association"
            }
        }
    ], [
        _minimalComposite | {
            status = {
                podIdentity = {
                    clusterName = "observed-cluster"
                    roleArn = "arn:aws:iam::123456789012:role/observed-role"
                }
            }
        }
    ])
]
items= _items
