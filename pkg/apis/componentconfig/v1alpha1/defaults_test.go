// Copyright (c) 2017 RioCorp Inc.

package v1alpha1

import (
	"encoding/json"
	"reflect"
	"testing"

	componentconfig "gitlab.com/rioos/beedi/pkg/apis/componentconfig"
)

func TestSchedulerDefaults(t *testing.T) {
	ks1 := &RioSchedulerConfiguration{}
	SetDefaults_RioSchedulerConfiguration(ks1)
	cm, err := componentconfig.ConvertObjToConfigMap("RioSchedulerConfiguration", ks1)
	if err != nil {
		t.Errorf("unexpected ConvertObjToConfigMap error %v", err)
	}

	ks2 := &RioSchedulerConfiguration{}
	if err = json.Unmarshal([]byte(cm.Data["RioSchedulerConfiguration"]), ks2); err != nil {
		t.Errorf("unexpected error unserializing scheduler config %v", err)
	}

	if !reflect.DeepEqual(ks2, ks1) {
		t.Errorf("Expected:\n%#v\n\nGot:\n%#v", ks1, ks2)
	}
}
