/* Copyright (c) 2018 Rio Advancement Inc. */

package utils

import (
	"log"

	uuid "github.com/nu7hatch/gouuid"
)

func NewUuid() string {
	u, err := uuid.NewV4()
	if err != nil {
		log.Panicf("can't generate new uuid4: %v", err)
	}
	return u.String()
}

func NewUuid5(nsUuid, s string) string {
	ns, err := uuid.ParseHex(nsUuid)
	if err != nil {
		log.Panicf("can't parse namespace uuid: %v", err)
	}
	u, err := uuid.NewV5(ns, []byte(s))
	if err != nil {
		log.Panicf("can't generate new uuid5: %v", err)
	}
	return u.String()
}
