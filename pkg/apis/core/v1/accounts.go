/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type Account struct {
	metav1.TypeMeta `json:"type_meta"`

	metav1.ObjectMeta `json:"object_meta"`

	Metadata map[string]string `json:"metadata"`

	Id string `json:"id"`

	Email string `json:"email"`

	FirstName string `json:"first_name"`

	LastName string `json:"last_name"`

	Token string `json:"token"`

	Roles []string `json:"rolls"`

	ApiKeys string `json:"api_key"`

	Flags int `json:"flags"`

	Password string `json:"password"`
}

// AccountList is the whole list of all Account which have been registered with master.
type AccountList struct {
	metav1.TypeMeta `json:"type_meta,inline"`

	metav1.ListMeta `json:"metadata,omitempty"`

	Items []Account
}
