// Package main generates the composition tests for PodIdentity: the shipped example, every way to name the cluster, every
// parameter, the values the function treats as missing, and the status.
package main

import (
	"fmt"
	"os"

	"sigs.k8s.io/yaml"

	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
)

func main() {
	tests := []metav1alpha1.CompositionTest{
		exampleObservedAssociation(),
		minimal(),
		clusterNameRef(),
		clusterNameSelector(),
		clusterNamedThreeWays(),
		everyParameter(),
		emptyValues(),
		statusFromObserved(),
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// minimalXR has only what the function needs.
func minimalXR() object {
	return podIdentity("minimal", "default", object{
		"region":         "us-east-2",
		"clusterName":    "named-cluster",
		"serviceAccount": object{"name": "minimal-sa", "namespace": "minimal-sa-namespace"},
	})
}

// clusterXR is the minimal XR with another name and another way to name its cluster.
func clusterXR(name string, cluster object) object {
	return podIdentity(name, "default", merge(object{
		"region":         "us-east-2",
		"serviceAccount": object{"name": "minimal-sa", "namespace": "minimal-sa-namespace"},
	}, cluster))
}

// minimal renders only what the function needs, with nothing observed.
func minimal() metav1alpha1.CompositionTest {
	return inlineTest("minimal", minimalXR(), nil,
		merge(composite(minimalXR()), object{
			"spec":   object{"crossplane": object{"(length(resourceRefs))": 2}},
			"status": object{"podIdentity": object{"clusterName": nil, "roleArn": nil}},
		}),
		merge(role(object{
			exactKeys:            []string{"forProvider", "managementPolicies", "providerConfigRef"},
			"managementPolicies": []string{"*"},
			"providerConfigRef":  providerConfigRef("default"),
			// No inlinePolicy and no managedPolicyArns: an empty list would remove the policies that are on the role.
			"forProvider": object{exactKeys: []string{"assumeRolePolicy"}},
		}), noExternalName()),
		merge(association(object{
			exactKeys:            []string{"forProvider", "managementPolicies", "providerConfigRef"},
			"managementPolicies": []string{"*"},
			"providerConfigRef":  providerConfigRef("default"),
			"forProvider": object{
				exactKeys:         []string{"clusterName", "namespace", "region", "roleArnSelector", "serviceAccount"},
				"clusterName":     "named-cluster",
				"namespace":       "minimal-sa-namespace",
				"region":          "us-east-2",
				"roleArnSelector": object{exactKeys: []string{"matchControllerRef"}, "matchControllerRef": true},
				"serviceAccount":  "minimal-sa",
			},
		}), noExternalName()),
	)
}

func clusterNameRef() metav1alpha1.CompositionTest {
	ref := object{
		"name":   "referenced-cluster",
		"policy": object{"resolution": "Optional", "resolve": "Always"},
	}
	return inlineTest("cluster-name-ref", clusterXR("cluster-name-ref", object{"clusterNameRef": ref}), nil,
		association(object{"forProvider": object{
			exactKeys:        []string{"clusterNameRef", "namespace", "region", "roleArnSelector", "serviceAccount"},
			"clusterNameRef": ref,
		}}),
	)
}

func clusterNameSelector() metav1alpha1.CompositionTest {
	selector := object{
		"matchControllerRef": false,
		"matchLabels":        object{"example.org/cluster": "selected", "example.org/stage": "test"},
		"policy":             object{"resolution": "Optional", "resolve": "IfNotPresent"},
	}
	return inlineTest("cluster-name-selector", clusterXR("cluster-name-selector", object{"clusterNameSelector": selector}), nil,
		association(object{"forProvider": object{
			exactKeys:             []string{"clusterNameSelector", "namespace", "region", "roleArnSelector", "serviceAccount"},
			"clusterNameSelector": selector,
		}}),
	)
}

// clusterNamedThreeWays: the function doesn't choose between them, and adds nothing to what the XR leaves out of the
// reference and the selector.
func clusterNamedThreeWays() metav1alpha1.CompositionTest {
	xr := clusterXR("cluster-named-three-ways", object{
		"clusterName":         "named-cluster",
		"clusterNameRef":      object{"name": "referenced-cluster"},
		"clusterNameSelector": object{"matchLabels": object{"example.org/cluster": "selected"}},
	})
	return inlineTest("cluster-named-three-ways", xr, nil,
		association(object{"forProvider": object{
			"clusterName":    "named-cluster",
			"clusterNameRef": object{exactKeys: []string{"name"}, "name": "referenced-cluster"},
			"clusterNameSelector": object{
				exactKeys:     []string{"matchLabels"},
				"matchLabels": object{"(length(keys(@)))": 1, "example.org/cluster": "selected"},
			},
		}}),
	)
}

// everyParameter sets each parameter to a value that differs from the default, from the example's and from the other
// values.
func everyParameter() metav1alpha1.CompositionTest {
	const (
		writePolicy = `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:PutObject","Resource":"*"}]}`
		readPolicy  = `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:GetObject","Resource":"*"}]}`
	)
	// Expected in the XR's order.
	inlinePolicy := []object{{"name": "write", "policy": writePolicy}, {"name": "read", "policy": readPolicy}}
	managedPolicyArns := []string{"arn:aws:iam::aws:policy/ReadOnlyAccess", "arn:aws:iam::123456789012:policy/another"}

	xr := podIdentity("other-identity", "other-namespace", object{
		"region":             "eu-central-1",
		"clusterName":        "other-cluster",
		"managementPolicies": []string{"Observe"},
		"providerConfigName": "other",
		"serviceAccount":     object{"name": "other-sa", "namespace": "other-sa-namespace"},
		"inlinePolicy":       inlinePolicy,
		"managedPolicyArns":  managedPolicyArns,
	})
	return inlineTest("every-parameter", xr, nil,
		merge(role(object{
			"managementPolicies": []string{"Observe"},
			"providerConfigRef":  providerConfigRef("other"),
			"forProvider":        object{"inlinePolicy": inlinePolicy, "managedPolicyArns": managedPolicyArns},
		}), namedAfter("other-identity")),
		merge(association(object{
			"managementPolicies": []string{"Observe"},
			"providerConfigRef":  providerConfigRef("other"),
			"forProvider": object{
				"clusterName":    "other-cluster",
				"namespace":      "other-sa-namespace",
				"region":         "eu-central-1",
				"serviceAccount": "other-sa",
			},
		}), namedAfter("other-identity")),
	)
}

// emptyValues: an empty value isn't always a missing one. Empty policy lists tell the provider to remove every policy from
// the role.
func emptyValues() metav1alpha1.CompositionTest {
	xr := podIdentity("empty-values", "default", object{
		"region":              "",
		"clusterName":         "",
		"clusterNameSelector": object{},
		"managementPolicies":  []string{},
		"providerConfigName":  "",
		"serviceAccount":      object{"name": "minimal-sa", "namespace": "minimal-sa-namespace"},
		"inlinePolicy":        []object{},
		"managedPolicyArns":   []string{},
	})
	return inlineTest("empty-values", xr, nil,
		role(object{
			exactKeys:            []string{"forProvider", "managementPolicies"}, // no providerConfigRef
			"managementPolicies": []string{"*"},
			"forProvider":        object{"inlinePolicy": []object{}, "managedPolicyArns": []string{}},
		}),
		association(object{
			exactKeys:            []string{"forProvider", "managementPolicies"},
			"managementPolicies": []string{"*"},
			"forProvider": object{
				// No clusterName and no clusterNameSelector.
				exactKeys: []string{"namespace", "region", "roleArnSelector", "serviceAccount"},
				"region":  "",
			},
		}),
	)
}

// statusFromObserved: each status field comes from its own resource.
func statusFromObserved() metav1alpha1.CompositionTest {
	observed := []object{
		merge(role(object{}), object{
			"metadata": object{"name": "observed-role", "namespace": "default"},
			"status":   object{"atProvider": object{"arn": "arn:aws:iam::123456789012:role/observed-role"}},
		}),
		merge(association(object{}), object{
			"metadata": object{"name": "observed-association", "namespace": "default"},
			"status": object{"atProvider": object{
				"clusterName": "observed-cluster",
				"roleArn":     "arn:aws:iam::123456789012:role/of-the-association",
			}},
		}),
	}
	return inlineTest("status-from-observed", minimalXR(), observed,
		merge(composite(minimalXR()), object{"status": object{"podIdentity": object{
			"clusterName": "observed-cluster",
			"roleArn":     "arn:aws:iam::123456789012:role/observed-role",
		}}}),
	)
}
