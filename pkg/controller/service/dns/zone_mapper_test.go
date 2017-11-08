/* Copyright (c) 2017 RioCorp Inc. */

package dns

import (
	"fmt"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"testing"
)

// service status is initializing
func TestNewZoneMapper(t *testing.T) {
	f := getFakeProviderAccess(t)
	if f == nil {
		t.Errorf("Zone access details are empty.")
	}

	table := []struct {
		fqdns    *v1.Service
		expected int
	}{
		{
			fqdns:    map[string]string{},
			expected: 0,
		},
		{

			fqdns: map[string]string{
				"ASM0001": "levi.megam.io",
			},
			expected: 1,
		},
		{
			fqdns: map[string]string{
				"ASM0001": "levi.megam.io",
				"ASM0001": "levi.riocorp.io",
			},
			expected: 1,
		},
		{
			fqdns: map[string]string{
				"ASM0001": "levi.riocorp.io",
			},
			expected: 0,
		},
	}

	for _, item := range table {
		z := NewZoneMapper(f, item)
		zm, err := z.Mapped()
		fmt.Println("---- Running %v", item)
		fmt.Printf("---> %#v", zm)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		} else if len(zm) != item.expected {
			t.Errorf("expected size %v, got %v ", item.expected, len(zm))
		}
	}

}
