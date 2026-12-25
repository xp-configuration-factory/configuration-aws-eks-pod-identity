package main

import "github.com/crossplane/function-sdk-go/resource"

// statusOf is the XR's status by field path. Other configurations read both
// fields instead of observing the AWS resources themselves.
func statusOf(in *input) map[string]any {
	podIdentity := map[string]any{}
	setReported(podIdentity, "clusterName", in, keyAssociation, "clusterName")
	setReported(podIdentity, "roleArn", in, keyRole, "arn")
	return map[string]any{"status.podIdentity": podIdentity}
}

// setReported sets key to a field of what the provider reports. It is null until
// the provider has reported anything, and left out when what it reports doesn't
// have the field.
func setReported(status map[string]any, key string, in *input, name resource.Name, field string) {
	var reported map[string]any
	if o, ok := in.observed[name]; ok {
		// An absent field leaves reported empty.
		_ = o.Resource.GetValueInto("status.atProvider", &reported)
	}
	if value, ok := reported[field]; ok {
		status[key] = value
	} else if len(reported) == 0 {
		status[key] = nil
	}
}
