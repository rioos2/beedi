/*
Copyright 2017 The RioOS Authors.
*/

package apis

import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"regexp"
	"strings"
)

var bootstrapGroupRegexp = regexp.MustCompile(`\A` + BootstrapGroupPattern + `\z`)

// ValidateBootstrapGroupName checks if the provided group name is a valid
// bootstrap group name. Returns nil if valid or a validation error if invalid.
// TODO(mattmoyer): this validation should migrate out to client-go (see https://github.com/rioos/client-go/issues/114)
func ValidateBootstrapGroupName(name string) error {
	if bootstrapGroupRegexp.Match([]byte(name)) {
		return nil
	}
	return fmt.Errorf("bootstrap group %q is invalid (must match %s)", name, BootstrapGroupPattern)
}

// ValidateUsages validates that the passed in string are valid usage strings for bootstrap tokens.
func ValidateUsages(usages []string) error {
	usageAuthentication := strings.TrimPrefix(BootstrapTokenUsageAuthentication, BootstrapTokenUsagePrefix)
	usageSigning := strings.TrimPrefix(BootstrapTokenUsageSigningKey, BootstrapTokenUsagePrefix)
	invalidUsages := sets.NewString()
	for _, usage := range usages {
		if usage != usageAuthentication && usage != usageSigning {
			invalidUsages.Insert(usage)
		}
	}
	if len(invalidUsages) > 0 {
		return fmt.Errorf("invalide bootstrap token usage string: %s, valid usage option: %s, %s", strings.Join(invalidUsages.List(), ","), usageAuthentication, usageSigning)
	}
	return nil
}

func BootstrapToken(data map[string]string) string {
	fmt.Printf(" \n data : ",data)
	fmt.Printf(" \n token-id : ",data["token-id"])
	fmt.Printf(" \n token-secret: ",data["token-secret"])

	return fmt.Sprintf("%s.%s",data["token-id"], data["token-secret"])
}
