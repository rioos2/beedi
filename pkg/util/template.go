// Copyright (c) 2018 Rio Advancement Inc.

package util

import (
	"bytes"
	"go/doc"
	"io"
	"strings"
	"text/template"
)

func wrap(indent string, s string) string {
	var buf bytes.Buffer
	doc.ToText(&buf, s, indent, indent+"  ", 80-len(indent))
	return buf.String()
}

// ExecuteTemplate executes templateText with data and output written to w.
func ExecuteTemplate(w io.Writer, templateText string, data interface{}) error {
	t := template.New("top")
	t.Funcs(template.FuncMap{
		"trim": strings.TrimSpace,
		"wrap": wrap,
	})
	template.Must(t.Parse(templateText))
	return t.Execute(w, data)
}

func ExecuteTemplateToString(templateText string, data interface{}) (string, error) {
	b := bytes.Buffer{}
	err := ExecuteTemplate(&b, templateText, data)
	return b.String(), err
}
