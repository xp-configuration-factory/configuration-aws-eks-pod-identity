package main

import (
	"encoding/json"
	"fmt"

	"k8s.io/utils/ptr"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
)

const (
	podIdentityAPIVersion = "aws.platform.upbound.io/v1alpha1"
	podIdentityKind       = "PodIdentity"

	// The composition resource names. Another name replaces the resource.
	roleName        = "iamRole"
	associationName = "podIdentityAssociation"

	resourceNameAnnotation = "crossplane.io/composition-resource-name"
	compositeLabel         = "crossplane.io/composite"

	// exactKeys lists every key an object has, so a field that must not be rendered turns the test red.
	exactKeys = "(sort(keys(@)))"
)

// An object is a resource, or a part of one, as a plain map: unlike the typed models it can carry an expression key.
type object = map[string]any

func podIdentity(name, namespace string, parameters object) object {
	return object{
		"apiVersion": podIdentityAPIVersion,
		"kind":       podIdentityKind,
		"metadata":   object{"name": name, "namespace": namespace},
		"spec":       object{"parameters": parameters},
	}
}

// composite is what finds xr in the render, without its input.
func composite(xr object) object {
	return object{"apiVersion": xr["apiVersion"], "kind": xr["kind"], "metadata": xr["metadata"]}
}

func role(spec object) object {
	return object{
		"apiVersion": "iam.aws.m.upbound.io/v1beta1",
		"kind":       "Role",
		"metadata":   object{"annotations": object{resourceNameAnnotation: roleName}},
		"spec":       spec,
	}
}

func association(spec object) object {
	return object{
		"apiVersion": "eks.aws.m.upbound.io/v1beta1",
		"kind":       "PodIdentityAssociation",
		"metadata":   object{"annotations": object{resourceNameAnnotation: associationName}},
		"spec":       spec,
	}
}

func providerConfigRef(name string) object {
	return object{"kind": "ProviderConfig", "name": name}
}

// noExternalName: the external name belongs to the provider. The key stands beside the annotations: inside them it would
// turn off the match on the resource name.
func noExternalName() object {
	return object{"metadata": object{`(annotations."crossplane.io/external-name" == null)`: true}}
}

// namedAfter expects the prefix of the name that Crossplane gives a resource the function leaves unnamed. A resource that
// the function names has no generateName.
func namedAfter(xr string) object {
	return object{"metadata": object{"generateName": xr + "-"}}
}

// merge returns a with the fields of b added, also those of the objects both have. For any other field in both, b's value
// is used.
func merge(a, b object) object {
	out := make(object, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		inA, okA := out[k].(object)
		inB, okB := v.(object)
		if okA && okB {
			v = merge(inA, inB)
		}
		out[k] = v
	}
	return out
}

// inlineTest renders xr.
func inlineTest(name string, xr object, observed []object, expected ...object) metav1alpha1.CompositionTest {
	test := compositionTest(name, observed, expected...)
	test.Spec.Xr = &xr
	return test
}

// compositionTest is a test that still lacks its XR.
func compositionTest(name string, observed []object, expected ...object) metav1alpha1.CompositionTest {
	test := metav1alpha1.CompositionTest{
		APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(name)},
		Spec: &metav1alpha1.CompositionTestSpec{
			CompositionPath: ptr.To("apis/podidentities/composition.yaml"),
			XrdPath:         ptr.To("apis/podidentities/definition.yaml"),
			AssertResources: &expected,
			TimeoutSeconds:  ptr.To(60),
			Validate:        ptr.To(false),
		},
	}
	if len(observed) > 0 {
		test.Spec.ObservedResources = &observed
	}
	return test
}

// toObject converts a model through JSON, which leaves out the fields that aren't set.
func toObject(model any) object {
	var o object
	bs, err := json.Marshal(model)
	if err == nil {
		err = json.Unmarshal(bs, &o)
	}
	if err != nil {
		panic(fmt.Sprintf("converting %T: %v", model, err))
	}
	return o
}
