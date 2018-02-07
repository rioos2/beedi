// Copyright (c) 2018 Rio Advancement Inc.

package fake

// FakeEvictions implements EvictionInterface
type FakeEvictions struct {
	Fake *FakePolicyV1beta1
	ns   string
}
