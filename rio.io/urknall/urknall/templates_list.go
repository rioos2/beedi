/* Copyright (c) 2018 Rio Advancement Inc. */
package main

import "fmt"

type templatesList struct {
	base
}

func (list *templatesList) Run() error {
	all, e := allUpstreamTemplates(list.Repo, list.RepoPath)
	if e != nil {
		return e
	}
	fmt.Printf("available templates: ")
	for _, name := range all.names() {
		fmt.Printf(" * " + name)
	}
	return nil
}
