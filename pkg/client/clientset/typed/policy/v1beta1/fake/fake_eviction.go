// Copyright (c) 2017 RioCorp Inc.

package fake

// FakeEvictions implements EvictionInterface
type FakeEvictions struct {
	Fake *FakePolicyV1beta1
	ns   string
}
