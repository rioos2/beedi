// Copyright (c) 2018 Rio Advancement Inc.

package tests

/*
import (
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/api/testapi"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	. "gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	utiltesting "gitlab.com/rioos/beedi/rio.io/client-go/util/testing"
)

func parseSelectorOrDie(s string) fields.Selector {
	selector, err := fields.ParseSelector(s)
	if err != nil {
		panic(err)
	}
	return selector
}

// buildQueryValues is a convenience function for knowing if a namespace should be in a query param or not
func buildQueryValues(query url.Values) url.Values {
	v := url.Values{}
	if query != nil {
		for key, values := range query {
			for _, value := range values {
				v.Add(key, value)
			}
		}
	}
	return v
}

func buildLocation(resourcePath string, query url.Values) string {
	return resourcePath + "?" + query.Encode()
}

func TestListWatchesCanList(t *testing.T) {
	fieldSelectorQueryParamName := metav1.FieldSelectorQueryParam(api.Registry.GroupOrDie(v1.GroupName).GroupVersion.String())
	table := []struct {
		location      string
		resource      string
		namespace     string
		fieldSelector fields.Selector
	}{
		// Node
		{
			location:      testapi.Default.ResourcePath("nodes", metav1.NamespaceAll, ""),
			resource:      "nodes",
			namespace:     metav1.NamespaceAll,
			fieldSelector: parseSelectorOrDie(""),
		},
		// pod with "assigned" field selector.
		{
			location: buildLocation(
				testapi.Default.ResourcePath("pods", metav1.NamespaceAll, ""),
				buildQueryValues(url.Values{fieldSelectorQueryParamName: []string{"spec.host="}})),
			resource:      "pods",
			namespace:     metav1.NamespaceAll,
			fieldSelector: fields.Set{"spec.host": ""}.AsSelector(),
		},
		// pod in namespace "foo"
		{
			location: buildLocation(
				testapi.Default.ResourcePath("pods", "foo", ""),
				buildQueryValues(url.Values{fieldSelectorQueryParamName: []string{"spec.host="}})),
			resource:      "pods",
			namespace:     "foo",
			fieldSelector: fields.Set{"spec.host": ""}.AsSelector(),
		},
	}
	for _, item := range table {
		handler := utiltesting.FakeHandler{
			StatusCode:   500,
			ResponseBody: "",
			T:            t,
		}
		server := httptest.NewServer(&handler)
		defer server.Close()
		client := clientset.NewForConfigOrDie(&restclient.Config{Host: server.URL, ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
		lw := NewListWatchFromClient(client.Core().RESTClient(), item.resource, item.namespace, item.fieldSelector)
		// This test merely tests that the correct request is made.
		lw.List(metav1.ListOptions{})
		handler.ValidateRequest(t, item.location, "GET", nil)
	}
}

// func TestListWatchesCanWatch(t *testing.T) {
// 	fieldSelectorQueryParamName := metav1.FieldSelectorQueryParam(api.Registry.GroupOrDie(v1.GroupName).GroupVersion.String())
// 	table := []struct {
// 		rv            string
// 		location      string
// 		resource      string
// 		namespace     string
// 		fieldSelector fields.Selector
// 	}{
// 		// Node
// 		{
// 			location: buildLocation(
// 				testapi.Default.ResourcePath("nodes", metav1.NamespaceAll, ""),
// 				buildQueryValues(url.Values{"watch": []string{"true"}})),
// 			rv:            "",
// 			resource:      "nodes",
// 			namespace:     metav1.NamespaceAll,
// 			fieldSelector: parseSelectorOrDie(""),
// 		},
// 		{
// 			location: buildLocation(
// 				testapi.Default.ResourcePath("nodes", metav1.NamespaceAll, ""),
// 				buildQueryValues(url.Values{"resourceVersion": []string{"42"}, "watch": []string{"true"}})),
// 			rv:            "42",
// 			resource:      "nodes",
// 			namespace:     metav1.NamespaceAll,
// 			fieldSelector: parseSelectorOrDie(""),
// 		},
// 		// pod with "assigned" field selector.
// 		{
// 			location: buildLocation(
// 				testapi.Default.ResourcePath("pods", metav1.NamespaceAll, ""),
// 				buildQueryValues(url.Values{fieldSelectorQueryParamName: []string{"spec.host="}, "resourceVersion": []string{"0"}, "watch": []string{"true"}})),
// 			rv:            "0",
// 			resource:      "pods",
// 			namespace:     metav1.NamespaceAll,
// 			fieldSelector: fields.Set{"spec.host": ""}.AsSelector(),
// 		},
// 		// pod with namespace foo and assigned field selector
// 		{
// 			location: buildLocation(
// 				testapi.Default.ResourcePath("pods", "foo", ""),
// 				buildQueryValues(url.Values{fieldSelectorQueryParamName: []string{"spec.host="}, "resourceVersion": []string{"0"}, "watch": []string{"true"}})),
// 			rv:            "0",
// 			resource:      "pods",
// 			namespace:     "foo",
// 			fieldSelector: fields.Set{"spec.host": ""}.AsSelector(),
// 		},
// 	}
//
// 	for _, item := range table {
// 		handler := utiltesting.FakeHandler{
// 			StatusCode:   500,
// 			ResponseBody: "",
// 			T:            t,
// 		}
// 		server := httptest.NewServer(&handler)
// 		defer server.Close()
// 		client := clientset.NewForConfigOrDie(&restclient.Config{Host: server.URL, ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
// 		lw := NewListWatchFromClient(client.Core().RESTClient(), item.resource, item.namespace, item.fieldSelector)
// 		// This test merely tests that the correct request is made.
// 		lw.Watch(metav1.ListOptions{ResourceVersion: item.rv})
// 		handler.ValidateRequest(t, item.location, "GET", nil)
// 	}
// }

type lw struct {
	list  runtime.Object
	watch watch.Interface
}

func (w lw) List(options metav1.ListOptions) (runtime.Object, error) {
	return w.list, nil
}

func (w lw) Watch(options metav1.ListOptions) (watch.Interface, error) {
	return w.watch, nil
}

func TestListWatchUntil(t *testing.T) {
	fw := watch.NewFake()
	go func() {
		var obj *v1.Pod
		fw.Modify(obj)
	}()
	listwatch := lw{
		list:  &v1.PodList{Items: []v1.Pod{{}}},
		watch: fw,
	}

	conditions := []watch.ConditionFunc{
		func(event watch.Event) (bool, error) {
			t.Logf("got %#v", event)
			return event.Type == watch.Added, nil
		},
		func(event watch.Event) (bool, error) {
			t.Logf("got %#v", event)
			return event.Type == watch.Modified, nil
		},
	}

	timeout := 10 * time.Second
	lastEvent, err := ListWatchUntil(timeout, listwatch, conditions...)
	if err != nil {
		t.Fatalf("expected nil error, got %#v", err)
	}
	if lastEvent == nil {
		t.Fatal("expected an event")
	}
	if lastEvent.Type != watch.Modified {
		t.Fatalf("expected MODIFIED event type, got %v", lastEvent.Type)
	}
	if got, isPod := lastEvent.Object.(*v1.Pod); !isPod {
		t.Fatalf("expected a pod event, got %#v", got)
	}
}
*/
