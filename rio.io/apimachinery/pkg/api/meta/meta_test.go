// Copyright (c) 2018 Rio Advancement Inc.

package meta

import (
	"math/rand"
	"reflect"
	"testing"

	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	metav1alpha1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1alpha1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/diff"

	fuzz "github.com/google/gofuzz"
)

func TestAsPartialObjectMetadata(t *testing.T) {
	f := fuzz.New().NilChance(.5).NumElements(0, 1).RandSource(rand.NewSource(1))

	for i := 0; i < 100; i++ {
		m := &metav1.ObjectMeta{}
		f.Fuzz(m)
		partial := AsPartialObjectMetadata(m)
		if !reflect.DeepEqual(&partial.ObjectMeta, m) {
			t.Fatalf("incomplete partial object metadata: %s", diff.ObjectReflectDiff(&partial.ObjectMeta, m))
		}
	}

	for i := 0; i < 100; i++ {
		m := &metav1alpha1.PartialObjectMetadata{}
		f.Fuzz(&m.ObjectMeta)
		partial := AsPartialObjectMetadata(m)
		if !reflect.DeepEqual(&partial.ObjectMeta, &m.ObjectMeta) {
			t.Fatalf("incomplete partial object metadata: %s", diff.ObjectReflectDiff(&partial.ObjectMeta, &m.ObjectMeta))
		}
	}
}
