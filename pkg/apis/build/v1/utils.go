// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation"
)

const (
	// BuildAssemblySuffix is the suffix used to append to a build assembly name given a build name
	BuildAssemblySuffix = "build"
)

var emptyFrom corev1.ObjectReference

// GetBuildAssemblyName returns name of the build assembly.
func GetBuildAssemblyName(build *Build) string {
	return apihelpers.GetAssemblyName(build.Name, BuildAssemblySuffix)
}

func StrategyType(strategy BuildStrategy) string {
	switch {
	case strategy.IsDockerBuild():
		return "Docker"
	case strategy.CustomStrategy != nil:
		return "Custom"
	case strategy.IsSourceBuild():
		return "Source"
	case strategy.JenkinsPipelineStrategy != nil:
		return "JenkinsPipeline"
	}
	return ""
}

func (b *Build) GetBuildStrategyType() BuildStrategyType {
	switch {
	case b.Spec.Strategy.IsDockerBuild():
		return DockerBuildStrategyType
	case b.Spec.Strategy.CustomStrategy != nil:
		return CustomBuildStrategyType
	case b.Spec.Strategy.IsSourceBuild():
		return SourceBuildStrategyType
	}
	return BuildStrategyType("Unknown")
}

func (b BuildStrategy) IsSourceBuild() bool {
	if b.SourceStrategy == nil {
		return true
	}
	return !b.SourceStrategy.IsEmpty()
}

func (b *BuildStrategy) IsDockerBuild() bool {
	if b.DockerStrategy == nil {
		return true
	}
	return !b.DockerStrategy.IsEmpty()
}

func (ds *DockerBuildStrategy) IsEmpty() bool {
	if ds.From == nil {
		return true
	}
	return *ds.From == emptyFrom
}

func (ds *SourceBuildStrategy) IsEmpty() bool {
	if ds.From == nil {
		return true
	}
	return *ds.From == emptyFrom
}

func SourceType(source BuildSource) string {
	var sourceType string
	if source.Git != nil {
		sourceType = "Git"
	}
	if source.Dockerfile != nil {
		if len(sourceType) != 0 {
			sourceType = sourceType + ","
		}
		sourceType = sourceType + "Dockerfile"
	}
	if source.Binary != nil {
		if len(sourceType) != 0 {
			sourceType = sourceType + ","
		}
		sourceType = sourceType + "Binary"
	}
	return sourceType
}

// LabelValue returns a string to use as a value for the Build
// label in a assembly. If the length of the string parameter exceeds
// the maximum label length, the value will be truncated.
func LabelValue(name string) string {
	if len(name) <= validation.DNS1123LabelMaxLength {
		return name
	}
	return name[:validation.DNS1123LabelMaxLength]
}

func (t *BuildTriggerPolicy) GenericWebHook() *WebHookTrigger {
	return t.webHookTrigger(GenericWebHookBuildTriggerType)
}

func (t *BuildTriggerPolicy) GitHubWebHook() *WebHookTrigger {
	return t.webHookTrigger(GitHubWebHookBuildTriggerType)
}

func (t *BuildTriggerPolicy) GitLabWebHook() *WebHookTrigger {
	return t.webHookTrigger(GitLabWebHookBuildTriggerType)
}

func (t *BuildTriggerPolicy) BitbucketWebHook() *WebHookTrigger {
	return t.webHookTrigger(BitbucketWebHookBuildTriggerType)
}

func (t *BuildTriggerPolicy) webHookTrigger(typ BuildTriggerType) *WebHookTrigger {
	for _, trigger := range t.WebHookTriggers {
		if trigger != nil && trigger.Type == typ {
			return trigger
		}
	}
	return nil
}

func (t *BuildTriggerCause) GenericWebHookCause() *CommonWebHookCause {
	return t.webHookCauses(GenericWebHookBuildTriggerType)
}

func (t *BuildTriggerCause) GitHubWebHookCause() *CommonWebHookCause {
	return t.webHookCauses(GitHubWebHookBuildTriggerType)
}

func (t *BuildTriggerCause) GitLabWebHookCause() *CommonWebHookCause {
	return t.webHookCauses(GitLabWebHookBuildTriggerType)
}

func (t *BuildTriggerCause) BitbucketWebHookCause() *CommonWebHookCause {
	return t.webHookCauses(BitbucketWebHookBuildTriggerType)
}

func (t *BuildTriggerCause) webHookCauses(typ BuildTriggerType) *CommonWebHookCause {
	for _, trigger := range t.WebhookCauses {
		if trigger != nil && trigger.Type == typ {
			return trigger
		}
	}
	return nil
}

func (sc *Build) NodeName() string {
	return sc.Metadata[RioosBuildNode]
}

func (sc *Build) AssemblyFactoryID() string {
	for _, owner := range sc.GetOwnerReferences() {
		if owner.Kind == "AssemblyFactory" {
			return owner.UID
		}
	}
	return ""
}

func (b *Build) NewObject() metav1.ObjectMeta {
	del := int64(2)
	block := true
	obj := &metav1.ObjectMeta{
		Namespace:   b.Namespace,
		Account:     b.Account,
		ClusterName: b.ClusterName,
		Name:        b.Name,
		Annotations: map[string]string{"rioos_sh/build": b.Name},
		Labels:      map[string]string{"rioos_sh/group": "custom_application"},
		DeletionGracePeriodSeconds: &del,
	}
	obj.Finalizers = []string{}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion:         b.APIVersion,
			Kind:               b.Kind,
			UID:                b.Id,
			Name:               b.Name,
			BlockOwnerDeletion: &block,
		},
	})
	return *obj
}

func (b *Build) NewBuildJob(action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Jobs",
			APIVersion: "v1",
		},
		ObjectMeta: b.NewObject(),
		Spec: &jobv1.Spec{
			Selector: map[string]string{"rioos_sh/build_name": b.Name},
			Group:    jobv1.BuildJob,
			Action:   action,
			NodeID:   b.NodeName(),
		},
		Status: &jobv1.JobStatus{
			Phase:   jobv1.JobPending,
			Message: "new job process initialzing",
			Conditions: []jobv1.JobCondition{
				{
					Type:   "",
					Status: "",
				},
			},
		},
	}
}
