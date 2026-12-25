package main

import (
	"context"
	"encoding/json"
	"maps"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

func mustResource(t *testing.T, v any) *fnv1.Resource {
	t.Helper()
	bs, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return &fnv1.Resource{Resource: resource.MustStructJSON(string(bs))}
}

func xr(t *testing.T, spec map[string]any) *fnv1.Resource {
	t.Helper()
	return mustResource(t, map[string]any{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "PodIdentity",
		"metadata":   map[string]any{"name": "orders", "namespace": "team-a"},
		"spec":       spec,
	})
}

// required are the parameters the function needs.
func required() map[string]any {
	return map[string]any{
		"region":         "eu-central-1",
		"serviceAccount": map[string]any{"name": "orders-sa", "namespace": "orders-ns"},
	}
}

func run(t *testing.T, req *fnv1.RunFunctionRequest) *fnv1.RunFunctionResponse {
	t.Helper()
	rsp, err := (&Function{log: logging.NewNopLogger()}).RunFunction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return rsp
}

func fatals(rsp *fnv1.RunFunctionResponse) []string {
	var msgs []string
	for _, r := range rsp.GetResults() {
		if r.GetSeverity() == fnv1.Severity_SEVERITY_FATAL {
			msgs = append(msgs, r.GetMessage())
		}
	}
	return msgs
}

// wantResources are the complete resources of an XR with only the required
// parameters. The composition test of the example has its own copy of the trust
// policy, byte for byte.
func wantResources() map[string]map[string]any {
	return map[string]map[string]any{
		"iamRole": {
			"apiVersion": "iam.aws.m.upbound.io/v1beta1",
			"kind":       "Role",
			"spec": map[string]any{
				"managementPolicies": []any{"*"},
				"forProvider":        map[string]any{"assumeRolePolicy": trustPolicy},
			},
		},
		"podIdentityAssociation": {
			"apiVersion": "eks.aws.m.upbound.io/v1beta1",
			"kind":       "PodIdentityAssociation",
			"spec": map[string]any{
				"managementPolicies": []any{"*"},
				"forProvider": map[string]any{
					"region":          "eu-central-1",
					"serviceAccount":  "orders-sa",
					"namespace":       "orders-ns",
					"roleArnSelector": map[string]any{"matchControllerRef": true},
				},
			},
		},
	}
}

func TestResources(t *testing.T) {
	cluster := map[string]any{
		"clusterName":    "named",
		"clusterNameRef": map[string]any{"name": "referenced", "policy": map[string]any{"resolution": "Optional", "resolve": "Always"}},
		"clusterNameSelector": map[string]any{
			"matchControllerRef": false,
			"matchLabels":        map[string]any{"example.org/cluster": "selected"},
			"policy":             map[string]any{"resolution": "Required", "resolve": "IfNotPresent"},
		},
	}
	// The spec fields that both resources get, and each one's own forProvider.
	type want struct{ both, role, association map[string]any }
	cases := map[string]struct {
		parameters map[string]any
		want       want
	}{
		"OnlyRequired": {},
		"ProviderConfig": {
			map[string]any{"providerConfigName": "other"},
			want{both: map[string]any{"providerConfigRef": map[string]any{"kind": "ProviderConfig", "name": "other"}}},
		},
		"ManagementPolicies": {
			map[string]any{"managementPolicies": []any{"Observe", "Create"}},
			want{both: map[string]any{"managementPolicies": []any{"Observe", "Create"}}},
		},
		"Policies": {
			map[string]any{
				"inlinePolicy":      []any{map[string]any{"name": "write", "policy": "{}"}, map[string]any{"name": "read"}, map[string]any{}},
				"managedPolicyArns": []any{"arn:z", "arn:a"},
			},
			want{role: map[string]any{
				"inlinePolicy":      []any{map[string]any{"name": "write", "policy": "{}"}, map[string]any{"name": "read"}, map[string]any{}},
				"managedPolicyArns": []any{"arn:z", "arn:a"},
			}},
		},
		// To the provider an empty list means to remove every policy.
		"EmptyPolicies": {
			map[string]any{"inlinePolicy": []any{}, "managedPolicyArns": []any{}},
			want{role: map[string]any{"inlinePolicy": []any{}, "managedPolicyArns": []any{}}},
		},
		"ClusterNamedThreeWays": {cluster, want{association: cluster}},
		"ClusterSelectorSetToItsZeroValues": {
			map[string]any{"clusterNameSelector": map[string]any{"matchControllerRef": false, "matchLabels": map[string]any{}}},
			want{association: map[string]any{"clusterNameSelector": map[string]any{"matchControllerRef": false, "matchLabels": map[string]any{}}}},
		},
		"LeftOutWhenEmpty": {parameters: map[string]any{
			"providerConfigName":  "",
			"managementPolicies":  []any{},
			"clusterName":         "",
			"clusterNameRef":      map[string]any{},
			"clusterNameSelector": map[string]any{},
		}},
		"PassedOnWhenEmpty": {
			map[string]any{"region": "", "serviceAccount": map[string]any{"name": "", "namespace": ""}, "clusterNameRef": map[string]any{"name": ""}},
			want{association: map[string]any{"region": "", "serviceAccount": "", "namespace": "", "clusterNameRef": map[string]any{"name": ""}}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			parameters := required()
			maps.Copy(parameters, tc.parameters)
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, map[string]any{"parameters": parameters})}})
			if r := rsp.GetResults(); len(r) != 0 {
				t.Fatalf("results: want none, got %v", r)
			}

			want := wantResources()
			for n, own := range map[string]map[string]any{"iamRole": tc.want.role, "podIdentityAssociation": tc.want.association} {
				spec := want[n]["spec"].(map[string]any)
				maps.Copy(spec, tc.want.both)
				maps.Copy(spec["forProvider"].(map[string]any), own)
			}

			got := map[string]map[string]any{}
			for n, r := range rsp.GetDesired().GetResources() {
				got[n] = r.GetResource().AsMap()
				if r.GetReady() != fnv1.Ready_READY_UNSPECIFIED {
					t.Errorf("%s: readiness is set, want it left to a later step", n)
				}
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("composed resources (-want +got):\n%s", diff)
			}
		})
	}
}

func TestStatus(t *testing.T) {
	reports := func(atProvider map[string]any) map[string]any {
		return map[string]any{"status": map[string]any{"atProvider": atProvider}}
	}
	cases := map[string]struct {
		observed map[string]any
		want     map[string]any
	}{
		"NothingObserved":   {nil, map[string]any{"clusterName": nil, "roleArn": nil}},
		"NothingReported":   {map[string]any{"iamRole": map[string]any{}, "podIdentityAssociation": reports(map[string]any{})}, map[string]any{"clusterName": nil, "roleArn": nil}},
		"OnlyRole":          {map[string]any{"iamRole": reports(map[string]any{"arn": "arn:role"})}, map[string]any{"clusterName": nil, "roleArn": "arn:role"}},
		"OnlyAssociation":   {map[string]any{"podIdentityAssociation": reports(map[string]any{"clusterName": "observed", "roleArn": "arn:other"})}, map[string]any{"clusterName": "observed", "roleArn": nil}},
		"FieldsNotReported": {map[string]any{"iamRole": reports(map[string]any{"id": "role"}), "podIdentityAssociation": reports(map[string]any{"id": "association"})}, map[string]any{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			observed := &fnv1.State{Composite: xr(t, map[string]any{"parameters": required()}), Resources: map[string]*fnv1.Resource{}}
			for n, r := range tc.observed {
				observed.Resources[n] = mustResource(t, r)
			}
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: observed})
			if f := fatals(rsp); len(f) != 0 {
				t.Fatalf("fatal results: %q", f)
			}
			want := map[string]any{"podIdentity": tc.want}
			if diff := cmp.Diff(want, rsp.GetDesired().GetComposite().GetResource().AsMap()["status"]); diff != "" {
				t.Errorf("status (-want +got):\n%s", diff)
			}
			if n := len(rsp.GetDesired().GetResources()); n != 2 {
				t.Errorf("desired resources: want 2, got %d", n)
			}
		})
	}
}

// Nothing is composed from an incomplete XR, and what earlier steps desire
// stays as it was.
func TestMissingParameters(t *testing.T) {
	without := func(name string) map[string]any {
		p := required()
		delete(p, name)
		return map[string]any{"parameters": p}
	}
	cases := map[string]struct {
		spec map[string]any
		want string
	}{
		"Parameters": {map[string]any{}, "required but not set: spec.parameters"},
		"Everything": {
			map[string]any{"parameters": map[string]any{}},
			"required but not set: spec.parameters.region, spec.parameters.serviceAccount",
		},
		"Region":         {without("region"), "required but not set: spec.parameters.region"},
		"ServiceAccount": {without("serviceAccount"), "required but not set: spec.parameters.serviceAccount"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			earlier := &fnv1.State{Resources: map[string]*fnv1.Resource{
				"earlier": mustResource(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"}),
			}}
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, tc.spec)}, Desired: earlier})
			if diff := cmp.Diff([]string{tc.want}, fatals(rsp)); diff != "" {
				t.Errorf("fatal results (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(earlier, rsp.GetDesired(), protocmp.Transform()); diff != "" {
				t.Errorf("desired state (-want +got):\n%s", diff)
			}
		})
	}
}

// What earlier pipeline steps desire is added to, never replaced.
func TestEarlierStepsAreKept(t *testing.T) {
	rsp := run(t, &fnv1.RunFunctionRequest{
		Observed: &fnv1.State{Composite: xr(t, map[string]any{"parameters": required()})},
		Desired: &fnv1.State{
			Composite: mustResource(t, map[string]any{"status": map[string]any{"earlier": "kept"}}),
			Resources: map[string]*fnv1.Resource{"earlier": mustResource(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"})},
		},
	})
	if f := fatals(rsp); len(f) != 0 {
		t.Fatalf("fatal results: %q", f)
	}
	for _, n := range []string{"earlier", "iamRole", "podIdentityAssociation"} {
		if _, ok := rsp.GetDesired().GetResources()[n]; !ok {
			t.Errorf("%s isn't desired", n)
		}
	}
	want := map[string]any{"earlier": "kept", "podIdentity": map[string]any{"clusterName": nil, "roleArn": nil}}
	if diff := cmp.Diff(want, rsp.GetDesired().GetComposite().GetResource().AsMap()["status"]); diff != "" {
		t.Errorf("status (-want +got):\n%s", diff)
	}
}

func TestSameResourceTwiceIsAnError(t *testing.T) {
	in := &input{parameters: &parameters{managementPolicies: []string{"*"}}}
	_, err := compose(in, []component{role{}, role{}}, nil)
	want := "more than one component builds the resource iamRole"
	if err == nil || err.Error() != want {
		t.Errorf("error: want %q, got %v", want, err)
	}
}
