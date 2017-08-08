// Copyright (c) 2017 RioCorp Inc.

package fake

// FakeEvictions implements EvictionInterface
type FakeEvictions struct {
	Fake *FakePolicy
	ns   string
}
