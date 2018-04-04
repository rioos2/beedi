// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	docker "github.com/fsouza/go-dockerclient"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation"
	"reflect"
	"time"
)

const (
	// BuildAssemblySuffix is the suffix used to append to a build assembly name given a build name
	BuildAssemblySuffix = "build"

	DockerPushSecretMountPath      = "/var/run/secrets/rioos_sh/push"
	DockerPullSecretMountPath      = "/var/run/secrets/rioos_sh/pull"
	SecretBuildSourceBaseMountPath = "/var/run/secrets/rioos_sh/build"
	SourceImagePullSecretMountPath = "/var/run/secrets/rioos_sh/source-image"

	// ExtractImageContentContainer is the name of the container that will
	// pull down input images and extract their content for input to the build.
	ExtractImageContentContainer = "extract-image-content"

	// GitCloneContainer is the name of the container that will clone the
	// build source repository and also handle binary input content.
	GitCloneContainer = "git-clone"
)

var emptyFrom corev1.ObjectReference

func getKind(myvar interface{}) string {
	if t := reflect.TypeOf(myvar); t.Kind() == reflect.Ptr {
		return t.Elem().Name()
	} else {
		return t.Name()
	}
}

func TypeMeta(object interface{}) metav1.TypeMeta {
	return metav1.TypeMeta{
		Kind:       getKind(object),
		APIVersion: "v1",
	}
}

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

func (bc *BuildConfig) IsEnabledWebHook() bool {
	if len(bc.Spec.Triggers) > 0 && bc.Spec.Triggers[0].WebHookTrigger != nil {
		return true
	}
	return false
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

func (b *Build) RemoveOldCondition(btype BuildConditionType) {
	copyCond := make([]BuildCondition, 0)
	if b.Status.Conditions == nil {
		b.Status.Conditions = copyCond
		return
	}
	for _, cond := range b.Status.Conditions {
		if btype != cond.Type {
			copyCond = append(copyCond, cond)
		}
	}
	b.Status.Conditions = copyCond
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

func (build *Build) GetBuildReadyTime() time.Time {
	var res time.Time
	for _, cond := range build.Status.Conditions {
		if cond.Type == BuildImageReady && cond.Status == ConditionTrue {
			res, _ = time.Parse(time.RFC3339, cond.LastTransitionTime)
			return res
		}
	}
	return res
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

func (b *BuildConfig) GetWebHookType() BuildTriggerType {
	for _, policy := range b.Spec.Triggers {
		switch {
		case policy.GitLabWebHook() != nil:
			return GitLabWebHookBuildTriggerType
		case policy.GitHubWebHook() != nil:
			return GitHubWebHookBuildTriggerType
		case policy.GogsWebHook() != nil:
			return GogsWebHookBuildTriggerType
		}
	}
	return BuildTriggerType("Unknown")
}

func (bc *BuildConfig) WebHookTrigger(typ BuildTriggerType) *WebHookTrigger {
	for _, policy := range bc.Spec.Triggers {
		trg := policy.webHookTrigger(typ)
		if trg != nil {
			return trg
		}
	}
	return nil
}

func (a *BuildConfig) OwnerID(kind string) string {
	for _, owner := range a.ObjectMeta.GetOwnerReferences() {
		if owner.Kind == kind {
			return owner.UID
		}
	}
	return ""
}

func (a *Build) OwnerID(kind string) string {
	for _, owner := range a.ObjectMeta.GetOwnerReferences() {
		if owner.Kind == kind {
			return owner.UID
		}
	}
	return ""
}

func (bc *BuildConfig) GitURL() string {
	if bc.Spec.Source.Git != nil {
		return bc.Spec.Source.Git.URI
	}
	return ""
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

func (t *BuildTriggerPolicy) GogsWebHook() *WebHookTrigger {
	return t.webHookTrigger(GogsWebHookBuildTriggerType)
}

func (t *BuildTriggerPolicy) BitbucketWebHook() *WebHookTrigger {
	return t.webHookTrigger(BitbucketWebHookBuildTriggerType)
}

func (t *BuildTriggerPolicy) webHookTrigger(typ BuildTriggerType) *WebHookTrigger {
	if t.WebHookTrigger != nil && t.WebHookTrigger.Type == typ {
		return t.WebHookTrigger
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
	if t.WebhookCause != nil && t.WebhookCause.Type == typ {
		return t.WebhookCause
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

func (b *Build) StrategyFrom() *corev1.ObjectReference {
	switch b.GetBuildStrategyType() {
	case DockerBuildStrategyType:
		return b.Spec.Strategy.DockerStrategy.From
	case CustomBuildStrategyType:
		return &b.Spec.Strategy.CustomStrategy.From
	case SourceBuildStrategyType:
		return b.Spec.Strategy.SourceStrategy.From
	}
	return nil
}

func (b *Build) TagReference() *TagReference {
	_, tagName := docker.ParseRepositoryTag(b.Spec.Output.To.Name)
	from := b.StrategyFrom()
	tg := &TagReference{
		Name:            tagName,
		ReferencePolicy: SourceTagReferencePolicy,
	}
	if from != nil {
		tg.From = &corev1.ObjectReference{
			Name:            from.Name,
			Kind:            from.Kind,
			APIVersion:      from.APIVersion,
			ResourceVersion: from.ResourceVersion,
			UID:             from.UID,
		}
	}
	return tg
}

func (b *Build) NewObject() metav1.ObjectMeta {
	del := int64(2)
	block := true
	obj := &metav1.ObjectMeta{
		Namespace:                  b.Namespace,
		Account:                    b.Account,
		ClusterName:                b.ClusterName,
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

func (bc *BuildConfig) NewObject() metav1.ObjectMeta {
	del := int64(2)
	block := true
	obj := &metav1.ObjectMeta{
		Namespace:                  bc.Namespace,
		Account:                    bc.Account,
		ClusterName:                bc.ClusterName,
		DeletionGracePeriodSeconds: &del,
	}
	obj.Finalizers = []string{}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion:         bc.APIVersion,
			Kind:               getKind(bc),
			UID:                bc.Id,
			Name:               bc.Name,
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

func (im *ImageMark) TagName() string {
	if im.Tag != nil {
		return im.Tag.Name
	}
	return ""
}

func (im *ImageMark) IsTagEmpty() bool {
	// TODO: deep equal
	return false
}
