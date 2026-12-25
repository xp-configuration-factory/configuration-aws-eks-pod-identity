package main

import "github.com/crossplane/function-sdk-go/resource"

// The composition resource names. Renaming one replaces the live resource, and
// running pods lose their AWS access.
const (
	keyRole        resource.Name = "iamRole"
	keyAssociation resource.Name = "podIdentityAssociation"
)
