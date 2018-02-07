// Copyright (c) 2018 Rio Advancement Inc.

package rbac

import (
	"reflect"
	"testing"

	rbac "gitlab.com/rioos/beedi/pkg/apis/rbac/v1beta1"
	rbacregistryvalidation "gitlab.com/rioos/beedi/pkg/registry/rbac/validation"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authentication/user"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authorization/authorizer"
)

func TestSubjectLocator(t *testing.T) {
	type actionToSubjects struct {
		action   authorizer.Attributes
		subjects []rbac.Subject
	}

	tests := []struct {
		name                string
		roles               []*rbac.Role
		roleBindings        []*rbac.RoleBinding
		clusterRoles        []*rbac.ClusterRole
		clusterRoleBindings []*rbac.ClusterRoleBinding

		superUser string

		actionsToSubjects []actionToSubjects
	}{
		{
			name: "no super user, star matches star",
			clusterRoles: []*rbac.ClusterRole{
				newClusterRole("admin", newRule("*", "*", "*", "*")),
			},
			clusterRoleBindings: []*rbac.ClusterRoleBinding{
				newClusterRoleBinding("admin", "User:super-admin", "Group:super-admins"),
			},
			roleBindings: []*rbac.RoleBinding{
				newRoleBinding("ns1", "admin", bindToClusterRole, "User:admin", "Group:admins"),
			},
			actionsToSubjects: []actionToSubjects{
				{
					&defaultAttributes{"", "", "get", "Pods", "", "ns1", ""},
					[]rbac.Subject{
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: user.SystemPrivilegedGroup},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "super-admin"},
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: "super-admins"},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "admin"},
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: "admins"},
					},
				},
				{
					// cluster role matches star in namespace
					&defaultAttributes{"", "", "*", "Pods", "", "*", ""},
					[]rbac.Subject{
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: user.SystemPrivilegedGroup},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "super-admin"},
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: "super-admins"},
					},
				},
				{
					// empty ns
					&defaultAttributes{"", "", "*", "Pods", "", "", ""},
					[]rbac.Subject{
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: user.SystemPrivilegedGroup},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "super-admin"},
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: "super-admins"},
					},
				},
			},
		},
		{
			name:      "super user, local roles work",
			superUser: "foo",
			clusterRoles: []*rbac.ClusterRole{
				newClusterRole("admin", newRule("*", "*", "*", "*")),
			},
			clusterRoleBindings: []*rbac.ClusterRoleBinding{
				newClusterRoleBinding("admin", "User:super-admin", "Group:super-admins"),
			},
			roles: []*rbac.Role{
				newRole("admin", "ns1", newRule("get", "*", "Pods", "*")),
			},
			roleBindings: []*rbac.RoleBinding{
				newRoleBinding("ns1", "admin", bindToRole, "User:admin", "Group:admins"),
			},
			actionsToSubjects: []actionToSubjects{
				{
					&defaultAttributes{"", "", "get", "Pods", "", "ns1", ""},
					[]rbac.Subject{
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: user.SystemPrivilegedGroup},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "foo"},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "super-admin"},
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: "super-admins"},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "admin"},
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: "admins"},
					},
				},
				{
					// verb matchies correctly
					&defaultAttributes{"", "", "create", "Pods", "", "ns1", ""},
					[]rbac.Subject{
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: user.SystemPrivilegedGroup},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "foo"},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "super-admin"},
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: "super-admins"},
					},
				},
				{
					// binding only works in correct ns
					&defaultAttributes{"", "", "get", "Pods", "", "ns2", ""},
					[]rbac.Subject{
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: user.SystemPrivilegedGroup},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "foo"},
						{Kind: rbac.UserKind, APIGroup: rbac.GroupName, Name: "super-admin"},
						{Kind: rbac.GroupKind, APIGroup: rbac.GroupName, Name: "super-admins"},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		ruleResolver, lister := rbacregistryvalidation.NewTestRuleResolver(tt.roles, tt.roleBindings, tt.clusterRoles, tt.clusterRoleBindings)
		a := SubjectAccessEvaluator{tt.superUser, lister, lister, ruleResolver}
		for i, action := range tt.actionsToSubjects {
			actualSubjects, err := a.AllowedSubjects(action.action)
			if err != nil {
				t.Errorf("case %q %d: error %v", tt.name, i, err)
			}
			if !reflect.DeepEqual(actualSubjects, action.subjects) {
				t.Errorf("case %q %d: expected\n%v\nactual\n%v", tt.name, i, action.subjects, actualSubjects)
			}
		}
	}
}
