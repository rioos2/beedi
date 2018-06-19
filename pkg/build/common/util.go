/* Copyright (c) 2018 Rio Advancement Inc. */

package common

import (
	"fmt"
	"sort"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	kapi "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	kclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	kerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	utilerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	"gitlab.com/rioos/beedi/third_party/forked/golang/expansion"

	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	buildutil "gitlab.com/rioos/beedi/pkg/build/util"
	buildclient "gitlab.com/rioos/beedi/pkg/client/clientset"
	buildlister "gitlab.com/rioos/beedi/pkg/client/listers/build/v1"

	// buildadmission "gitlab.com/rioos/beedi/pkg/build/admission"
	// envresolve "gitlab.com/rioos/beedi/pkg/assembly/envresolve"

	"github.com/golang/glog"
)

type ByCreationTimestamp []*buildapi.Build

func (b ByCreationTimestamp) Len() int {
	return len(b)
}

func (b ByCreationTimestamp) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}

func (b ByCreationTimestamp) Less(i, j int) bool {
	return !b[j].CreationTimestamp.Time.After(b[i].CreationTimestamp.Time)
}

// HandleBuildPruning handles the deletion of old successful and failed builds
// based on settings in the BuildConfig.
func HandleBuildPruning(buildConfigName string, namespace string, buildLister buildlister.BuildLister, buildConfigLister buildlister.BuildConfigLister, buildDeleter buildclient.Interface) error {
	buildConfig, err := buildConfigLister.Get(buildConfigName)
	if err != nil {
		return err
	}

	if buildConfig.Spec.Strategy.JenkinsPipelineStrategy != nil {
		glog.V(4).Infof("Build pruning for %s/%s is handled by Jenkins, skipping.", buildConfig.Namespace, buildConfig.Name)
		return nil
	}

	var buildsToDelete []*buildapi.Build
	var errList []error

	if buildConfig.Spec.SuccessfulBuildsHistoryLimit != nil {
		successfulBuilds, err := buildutil.BuildConfigBuilds(buildLister, namespace, buildConfigName, func(build *buildapi.Build) bool { return build.Status.Phase == buildapi.BuildPhaseComplete })
		if err != nil {
			return err
		}
		sort.Sort(ByCreationTimestamp(successfulBuilds))

		successfulBuildsHistoryLimit := int(*buildConfig.Spec.SuccessfulBuildsHistoryLimit)
		glog.V(4).Infof("Current builds: %v, SuccessfulBuildsHistoryLimit: %v", len(successfulBuilds), successfulBuildsHistoryLimit)
		if len(successfulBuilds) > successfulBuildsHistoryLimit {
			glog.V(4).Infof("Preparing to prune %v of %v old successful builds, successfulBuildsHistoryLimit set to %v", (len(successfulBuilds) - successfulBuildsHistoryLimit), len(successfulBuilds), successfulBuildsHistoryLimit)
			buildsToDelete = append(buildsToDelete, successfulBuilds[successfulBuildsHistoryLimit:]...)
		}
	}

	if buildConfig.Spec.FailedBuildsHistoryLimit != nil {
		failedBuilds, err := buildutil.BuildConfigBuilds(buildLister, namespace, buildConfigName, func(build *buildapi.Build) bool {
			return (build.Status.Phase == buildapi.BuildPhaseFailed || build.Status.Phase == buildapi.BuildPhaseCancelled || build.Status.Phase == buildapi.BuildPhaseError)
		})
		if err != nil {
			return err
		}
		sort.Sort(ByCreationTimestamp(failedBuilds))

		failedBuildsHistoryLimit := int(*buildConfig.Spec.FailedBuildsHistoryLimit)
		glog.V(4).Infof("Current builds: %v, FailedBuildsHistoryLimit: %v", len(failedBuilds), failedBuildsHistoryLimit)
		if len(failedBuilds) > failedBuildsHistoryLimit {
			glog.V(4).Infof("Preparing to prune %v of %v old failed builds, failedBuildsHistoryLimit set to %v", (len(failedBuilds) - failedBuildsHistoryLimit), len(failedBuilds), failedBuildsHistoryLimit)
			buildsToDelete = append(buildsToDelete, failedBuilds[failedBuildsHistoryLimit:]...)
		}
	}

	for i, b := range buildsToDelete {
		glog.V(4).Infof("Pruning old build[%d]: %s/%s", i, b.Namespace, b.Name)
		// if err := buildDeleter.DeleteBuild(buildsToDelete[i]); err != nil {
		// 	errList = append(errList, err)
		// }
	}
	if errList != nil {
		return kerrors.NewAggregate(errList)
	}

	return nil
}

func SetBuildAssemblyNameAnnotation(build *buildapi.Build, assemblyName string) {
	if build.Annotations == nil {
		build.Annotations = map[string]string{}
	}
	build.Annotations[buildapi.BuildAssemblyNameAnnotation] = assemblyName
}

func HasBuildAssemblyNameAnnotation(build *buildapi.Build) bool {
	if build.Annotations == nil {
		return false
	}
	_, hasAnnotation := build.Annotations[buildapi.BuildAssemblyNameAnnotation]
	return hasAnnotation
}

// ErrEnvVarResolver is an error type for build environment resolution errors
type ErrEnvVarResolver struct {
	message kerrors.Aggregate
}

// Error returns a string representation of the error
func (e ErrEnvVarResolver) Error() string {
	return fmt.Sprintf("%v", e.message)
}

// ResolveValueFrom resolves valueFrom references in build environment variables
// including references to existing environment variables, jsonpath references to
// the build object, secrets, and settingmaps.
// The build.Strategy.BuildStrategy.Env is replaced with the resolved references.
func ResolveValueFrom(assembly *v1.Assembly, client kclientset.Interface) error {
	var outputEnv []kapi.EnvVar
	var allErrs []error
	// TODO: have to change once understand this purpose
	build, _, err := &buildapi.Build{}, "", fmt.Errorf("not migrated fully")
	// build, version, err := buildadmission.GetBuildFromPod(&v1.Pod{})
	if err != nil {
		return nil
	}

	mapEnvs := map[string]string{}
	mapping := expansion.MappingFuncFor(mapEnvs)
	inputEnv := buildutil.GetBuildEnv(build)
	// store := envresolve.NewResourceStore()

	for _, e := range inputEnv {
		var value string

		if e.Value != "" {
			value = expansion.Expand(e.Value, mapping)
		} else if e.ValueFrom != nil {
			// value, err = envresolve.GetEnvVarRefValue(client, build.Namespace, store, e.ValueFrom, build, nil)
			// if err != nil {
			// 	allErrs = append(allErrs, err)
			continue
			// }
		}

		outputEnv = append(outputEnv, kapi.EnvVar{Name: e.Name, Value: value})
		mapEnvs[e.Name] = value
	}

	if len(allErrs) > 0 {
		return ErrEnvVarResolver{utilerrors.NewAggregate(allErrs)}
	}

	buildutil.SetBuildEnv(build, outputEnv)
	// buildadmission.SetBuildInPod(&v1.Pod{}, build, version)
	return fmt.Errorf("not migrated fully")
}
