/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

/*
import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gopkg.in/check.v1"
	//"testing"
	//constants"gitlab.com/rioos/beedi/rio.io/libgo/utils"
	//"gitlab.com/rioos/beedi/rio.io/libgo/events"
	"io"
	"os"
	"bytes"
)

var _ = check.Suite(&S{})
var ubuntudeletepartition *UbuntuDeletePartitions

//func Test(t *testing.T) { check.TestingT(t) }

func (s *S) TestNewTemplate(c *check.C) {
	b := templates.NewTemplate()
	c.Assert(b, check.NotNil)
}

func (s *S) TestZapTemplate(c *check.C) {
	ubuntudeletepartition = &UbuntuDeletePartitions{}
	c.Assert(ubuntudeletepartition, check.NotNil)
	templates.Register("UbuntuDeletePartitions", ubuntudeletepartition)

	a := templates.Template{Name: "UbuntuDeletePartitions", Host: "192.168.0.103", UserName: "rajthilak", Password: "team4megam"}
	m := make(map[string]string)
	m["Disk"] = "sda"
	a.Options = m
	c.Assert(a, check.NotNil)
	abc := []string{"email=rajeshr@megam.io"}
	var t io.Writer
	var outBuffer bytes.Buffer
	writer := io.MultiWriter(t, &outBuffer, os.Stdout)
	d := a.Run(writer, abc)
	c.Assert(d, check.NotNil)
}

/*
func SetEventsWrap() error {
    mi := make(map[string]map[string]string)
    mp := make(map[string]string)
    mp["scylla_host"] = "192.168.0.116"
    mp["scylla_keyspace"] = "megdc"
    mi[constants.META] = mp
    return events.NewWrap(mi)
}
*/
