package strategy

import (
	// "errors"
	// "fmt"
	//
	// "github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	// "gitlab.com/rioos/beedi/pkg/api/legacyscheme"

	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	// buildutil "gitlab.com/rioos/beedi/pkg/build/util"
)

// CustomBuildStrategy creates a build using a custom builder image.
type CustomBuildStrategy struct {
	// Codec is the codec to use for encoding the output assembly.
	// IMPORTANT: This may break backwards compatibility when
	// it changes.
	Codec runtime.Codec
}

// CreateBuildAssembly creates the assembly to be used for the Custom build
func (bs *CustomBuildStrategy) CreateBuildAssembly(build *buildapi.Build) (*v1.Assembly, error) {
	/*strategy := build.Spec.Strategy.CustomStrategy
	if strategy == nil {
		return nil, errors.New("CustomBuildStrategy cannot be executed without CustomStrategy parameters")
	}

	codec := bs.Codec
	if len(strategy.BuildAPIVersion) != 0 {
		gv, err := schema.ParseGroupVersion(strategy.BuildAPIVersion)
		if err != nil {
			return nil, &FatalError{fmt.Sprintf("failed to parse buildAPIVersion specified in custom build strategy (%q): %v", strategy.BuildAPIVersion, err)}
		}
		codec = legacyscheme.Codecs.LegacyCodec(gv)
	}

	data, err := runtime.Encode(codec, build)
	if err != nil {
		return nil, fmt.Errorf("failed to encode the build: %v", err)
	}

	containerEnv := []v1.EnvVar{{Name: "BUILD", Value: string(data)}}

	if build.Spec.Source.Git != nil {
		addSourceEnvVars(build.Spec.Source, &containerEnv)
	}
	addOriginVersionVar(&containerEnv)

	if build.Spec.Output.To != nil {
		addOutputEnvVars(build.Spec.Output.To, &containerEnv)
		if err != nil {
			return nil, fmt.Errorf("failed to parse the output docker tag %q: %v", build.Spec.Output.To.Name, err)
		}
	}

	if len(strategy.From.Name) == 0 {
		return nil, errors.New("CustomBuildStrategy cannot be executed without image")
	}

	if len(strategy.Env) > 0 {
		containerEnv = append(containerEnv, strategy.Env)
	}

	if strategy.ExposeDockerSocket {
		glog.V(2).Infof("ExposeDockerSocket is enabled for %s build", build.Name)
		containerEnv = append(containerEnv, v1.EnvVar{Name: "DOCKER_SOCKET", Value: dockerSocketPath})
	}

	serviceAccount := build.Spec.ServiceAccount
	if len(serviceAccount) == 0 {
		serviceAccount = buildutil.BuilderServiceAccountName
	}

	privileged := true
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      buildapi.GetBuildAssemblyName(build),
			Namespace: build.Namespace,
			Labels:    getAssemblyLabels(build),
		},
		Spec: v1.AssemblySpec{
			ServiceAccountName: serviceAccount,
			Containers: []v1.Container{
				{
					Name:  "custom-build",
					Image: strategy.From.Name,
					Env:   containerEnv,
					// TODO: run unprivileged https://github.com/openshift/origin/issues/662
					SecurityContext: &v1.SecurityContext{
						Privileged: &privileged,
					},
					TerminationMessagePolicy: v1.TerminationMessageFallbackToLogsOnError,
				},
			},
			RestartPolicy: v1.RestartPolicyNever,
			NodeSelector:  build.Spec.NodeSelector,
		},
	}
	if build.Spec.CompletionDeadlineSeconds != nil {
		assembly.Spec.ActiveDeadlineSeconds = build.Spec.CompletionDeadlineSeconds
	}

	if !strategy.ForcePull {
		assembly.Spec.Containers[0].ImagePullPolicy = v1.PullIfNotPresent
	} else {
		glog.V(2).Infof("ForcePull is enabled for %s build", build.Name)
		assembly.Spec.Containers[0].ImagePullPolicy = v1.PullAlways
	}
	assembly.Spec.Containers[0].Resources = build.Spec.Resources
	if build.Spec.Source.Binary != nil {
		assembly.Spec.Containers[0].Stdin = true
		assembly.Spec.Containers[0].StdinOnce = true
	}

	if strategy.ExposeDockerSocket {
		setupDockerSocket(assembly)
		setupDockerSecrets(assembly, &assembly.Spec.Containers[0], build.Spec.Output.PushSecret, strategy.PullSecret, build.Spec.Source.Images)
	}
	setOwnerReference(assembly, build)
	setupSourceSecrets(assembly, &assembly.Spec.Containers[0], build.Spec.Source.SourceSecret)
	setupInputSecrets(assembly, &assembly.Spec.Containers[0], build.Spec.Source.Secrets)
	setupAdditionalSecrets(assembly, &assembly.Spec.Containers[0], build.Spec.Strategy.CustomStrategy.Secrets)
	*/
	assembly := &v1.Assembly{}
	return assembly, nil
}
