/* Copyright (c) 2018 Rio Advancement Inc. */

package communicator

import (
	"bytes"
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/handler"
	"io"
	"os"
	"reflect"
	"strings"
)

var mainurkRunner *UrkRunner

func init() {
	mainurkRunner = &UrkRunner{}
	Register("urknall", mainurkRunner)
}

type UrkRunner struct {
	wrappedparms *handler.WrappedParms
	writer       io.Writer
	inputs       map[string]string
	output       *bytes.Buffer
}

func NewUrkRunner() (Runner, error) {
	var outBuffer bytes.Buffer
	ur := &UrkRunner{}
	ur.output = &outBuffer
	ur.inputs = map[string]string{}
	return ur, nil
}

func (runner *UrkRunner) Run(packages []string, i *handler.WrappedParms) (r Runner, err error) {
	runner.writer = io.MultiWriter(runner.output, os.Stdout)
	i.IfNoneAddPackages(packages)
	if h, err := handler.NewHandler(i); err != nil {
		return nil, err
	} else if err = h.Run(runner.writer, runner.inputs); err != nil {
		return nil, err
	}
	s := runner.String()
	if strings.Contains(s, "Failed to initiate user") {
		err = fmt.Errorf("User doesn't have passwordless root access")

		return
	} else if strings.Contains(s, "ssh: handshake failed") {
		err = fmt.Errorf("Wrong username or password")
		return
	}
	return
}

func (runner *UrkRunner) String() string {
	return runner.output.String()
}

func Clear(v interface{}) {
	p := reflect.ValueOf(v).Elem()
	p.Set(reflect.Zero(p.Type()))
}
