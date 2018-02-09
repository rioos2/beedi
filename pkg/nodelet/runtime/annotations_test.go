/* Copyright (c) 2018 Rio Advancement Inc. */

package runtime

// libvirttools

import (
	"reflect"
	"testing"
)

func TestVirtletAnnotations(t *testing.T) {
	for _, testCase := range []struct {
		name        string
		annotations map[string]string
		// va being nil means invalid annotations
		va *VirtletAnnotations
	}{
		{
			name:        "nil annotations",
			annotations: nil,
			va: &VirtletAnnotations{
				VCPUCount:  1,
				DiskDriver: "scsi",
			},
		},
		{
			name:        "empty annotations",
			annotations: map[string]string{},
			va: &VirtletAnnotations{
				VCPUCount:  1,
				DiskDriver: "scsi",
			},
		},
		{
			name:        "negative vcpu count (default)",
			annotations: map[string]string{"VirtletVCPUCount": "-1"},
			va: &VirtletAnnotations{
				VCPUCount:  1,
				DiskDriver: "scsi",
			},
		},
		{
			name:        "zero vcpu count (default)",
			annotations: map[string]string{"VirtletVCPUCount": "0"},
			va: &VirtletAnnotations{
				VCPUCount:  1,
				DiskDriver: "scsi",
			},
		},
		{
			name:        "vcpu count specified",
			annotations: map[string]string{"VirtletVCPUCount": "4"},
			va: &VirtletAnnotations{
				VCPUCount:  4,
				DiskDriver: "scsi",
			},
		},
		{
			name: "cloud-init yaml and ssh keys",
			annotations: map[string]string{
				"VirtletCloudInitMetaData": `
                                  instance-id: foobar`,
				"VirtletCloudInitUserData": `
                                  users:
                                  - name: cloudy`,
				// empty lines are ignored
				"VirtletSSHKeys": "key1\n\nkey2\n",
			},
			va: &VirtletAnnotations{
				VCPUCount: 1,
				MetaData: map[string]interface{}{
					"instance-id": "foobar",
				},
				UserData: map[string]interface{}{
					"users": []interface{}{
						map[string]interface{}{
							"name": "cloudy",
						},
					},
				},
				SSHKeys:    []string{"key1", "key2"},
				DiskDriver: "scsi",
			},
		},
		{
			name: "cloud-init user data overwrite set",
			annotations: map[string]string{
				"VirtletCloudInitUserDataOverwrite": "true",
			},
			va: &VirtletAnnotations{
				VCPUCount:         1,
				UserDataOverwrite: true,
				DiskDriver:        "scsi",
			},
		},
		{
			name: "cloud-init user data script",
			annotations: map[string]string{
				"VirtletCloudInitUserDataScript": "#!/bin/sh\necho hi\n",
			},
			va: &VirtletAnnotations{
				VCPUCount:      1,
				UserDataScript: "#!/bin/sh\necho hi\n",
				DiskDriver:     "scsi",
			},
		},
		// bad metadata items follow
		{
			name:        "bad vcpu count",
			annotations: map[string]string{"VirtletVCPUCount": "256"},
		},
		{
			name:        "bad disk driver",
			annotations: map[string]string{"VirtletDiskDriver": "ducttape"},
		},
		{
			name: "bad cloud-init meta-data",
			annotations: map[string]string{
				"VirtletCloudInitMetaData": "{",
			},
		},
		{
			name: "bad cloud-init user-data",
			annotations: map[string]string{
				"VirtletCloudInitUserData": "{",
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			va, err := LoadAnnotations(testCase.annotations)
			switch {
			case testCase.va == nil && err == nil:
				t.Errorf("invalid annotations considered valid:\n%#v", testCase.annotations)
			case testCase.va != nil && err != nil:
				t.Errorf("unexpected error %q loading annotations:\n%#v", err, testCase.annotations)
			case testCase.va != nil:
				if !reflect.DeepEqual(testCase.va, va) {
					t.Errorf("virtlet annotations mismatch: got\n%#v\ninstead of\n%#v", va, testCase.va)
				}
			}
		})
	}
}
