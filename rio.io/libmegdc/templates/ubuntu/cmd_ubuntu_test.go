/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	//"fmt"
	//"strings"
	"testing"

	"gopkg.in/check.v1"
)

type S struct{}

var _ = check.Suite(&S{})

func Test(t *testing.T) { check.TestingT(t) }

/*func (s *S) TestSubnetMaskLocalSize(c *check.C) {
  a, _ := IPNet().Mask.Size()
	c.Assert(a, check.Equals, 22)
}

func (s *S) TestSubnetMaskIP(c *check.C) {
	st := strings.Split(IP(""), ".")
	p := st[0 : len(st)-1]
	p = append(p, "0")
	si := fmt.Sprintf("%s/%d", strings.Join(p, "."), 24)
	c.Assert(si, check.Equals, "192.168.1.0/24")
}
*/
