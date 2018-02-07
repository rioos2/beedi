/* Copyright (c) 2018 Rio Advancement Inc. */

package utils

import (
	"net"
	"time"
)

func Dial(socket string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("unix", socket, timeout)
}
