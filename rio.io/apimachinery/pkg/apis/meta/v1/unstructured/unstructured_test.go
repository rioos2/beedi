// Copyright (c) 2018 Rio Advancement Inc.

package unstructured

import "testing"

func TestUnstructuredList(t *testing.T) {
	list := &UnstructuredList{
		Object: map[string]interface{}{"kind": "List", "api_version": "v1"},
		Items: []Unstructured{
			{Object: map[string]interface{}{"kind": "Pod", "api_version": "v1", "metadata": map[string]interface{}{"name": "test"}}},
		},
	}
	content := list.UnstructuredContent()
	items := content["items"].([]interface{})
	if len(items) != 1 {
		t.Fatalf("unexpected items: %#v", items)
	}
	if getNestedField(items[0].(map[string]interface{}), "metadata", "name") != "test" {
		t.Fatalf("unexpected fields: %#v", items[0])
	}
}
