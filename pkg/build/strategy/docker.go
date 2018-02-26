package strategy

import (
	// "fmt"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"

	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	// buildutil "gitlab.com/rioos/beedi/pkg/build/util"
)

// DockerBuildStrategy creates a Docker build using a Docker builder image.
type DockerBuildStrategy struct {
	Image string
	// Codec is the codec to use for encoding the output assembly.
	// IMPORTANT: This may break backwards compatibility when
	// it changes.
	Codec runtime.Codec
}

// CreateBuildAssembly creates the assembly to be used for the Docker build
// TODO: Make the Assembly definition configurable
func (bs *DockerBuildStrategy) CreateBuildAssembly(build *buildapi.Build) (*v1.Assembly, error) {
	/*
		data, err := runtime.Encode(bs.Codec, build)
		if err != nil {
			return nil, fmt.Errorf("failed to encode the build: %v", err)
		}

		privileged := true
		strategy := build.Spec.Strategy.DockerStrategy

		containerEnv := []v1.EnvVar{
			{Name: "BUILD", Value: string(data)},
		}

		addSourceEnvVars(build.Spec.Source, &containerEnv)
		addOriginVersionVar(&containerEnv)

		if len(strategy.Env) > 0 {
			buildutil.MergeTrustedEnvWithoutDuplicates(strategy.Env, &containerEnv, true)
		}

		serviceAccount := build.Spec.ServiceAccount
		if len(serviceAccount) == 0 {
			serviceAccount = buildutil.BuilderServiceAccountName
		}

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
						Name:    "docker-build",
						Image:   bs.Image,
						Command: []string{"openshift-docker-build"},
						Env:     copyEnvVarSlice(containerEnv),
						// TODO: run unprivileged https://github.com/openshift/origin/issues/662
						SecurityContext: &v1.SecurityContext{
							Privileged: &privileged,
						},
						TerminationMessagePolicy: v1.TerminationMessageFallbackToLogsOnError,
						VolumeMounts: []v1.VolumeMount{
							{
								Name:      "buildworkdir",
								MountPath: buildutil.BuildWorkDirMount,
							},
						},
						ImagePullPolicy: v1.PullIfNotPresent,
						Resources:       build.Spec.Resources,
					},
				},
				Volumes: []v1.Volume{
					{
						Name: "buildworkdir",
						VolumeSource: v1.VolumeSource{
							EmptyDir: &v1.EmptyDirVolumeSource{},
						},
					},
				},
				RestartPolicy: v1.RestartPolicyNever,
				NodeSelector:  build.Spec.NodeSelector,
			},
		}

		// can't conditionalize the manage-dockerfile init container because we don't
		// know until we've cloned, whether or not we've got a dockerfile to manage
		// (also if it's a docker type build, we should always have a dockerfile to manage)
		if build.Spec.Source.Git != nil || build.Spec.Source.Binary != nil {
			gitCloneContainer := v1.Container{
				Name:    GitCloneContainer,
				Image:   bs.Image,
				Command: []string{"openshift-git-clone"},
				Env:     copyEnvVarSlice(containerEnv),
				TerminationMessagePolicy: v1.TerminationMessageFallbackToLogsOnError,
				VolumeMounts: []v1.VolumeMount{
					{
						Name:      "buildworkdir",
						MountPath: buildutil.BuildWorkDirMount,
					},
				},
				ImagePullPolicy: v1.PullIfNotPresent,
				Resources:       build.Spec.Resources,
			}
			if build.Spec.Source.Binary != nil {
				gitCloneContainer.Stdin = true
				gitCloneContainer.StdinOnce = true
			}
			setupSourceSecrets(assembly, &gitCloneContainer, build.Spec.Source.SourceSecret)
			assembly.Spec.InitContainers = append(assembly.Spec.InitContainers, gitCloneContainer)
		}
		if len(build.Spec.Source.Images) > 0 {
			extractImageContentContainer := v1.Container{
				Name:    ExtractImageContentContainer,
				Image:   bs.Image,
				Command: []string{"openshift-extract-image-content"},
				Env:     copyEnvVarSlice(containerEnv),
				// TODO: run unprivileged https://github.com/openshift/origin/issues/662
				SecurityContext: &v1.SecurityContext{
					Privileged: &privileged,
				},
				TerminationMessagePolicy: v1.TerminationMessageFallbackToLogsOnError,
				VolumeMounts: []v1.VolumeMount{
					{
						Name:      "buildworkdir",
						MountPath: buildutil.BuildWorkDirMount,
					},
				},
				ImagePullPolicy: v1.PullIfNotPresent,
				Resources:       build.Spec.Resources,
			}
			setupDockerSecrets(assembly, &extractImageContentContainer, build.Spec.Output.PushSecret, strategy.PullSecret, build.Spec.Source.Images)
			assembly.Spec.InitContainers = append(assembly.Spec.InitContainers, extractImageContentContainer)
		}
		assembly.Spec.InitContainers = append(assembly.Spec.InitContainers,
			v1.Container{
				Name:    "manage-dockerfile",
				Image:   bs.Image,
				Command: []string{"openshift-manage-dockerfile"},
				Env:     copyEnvVarSlice(containerEnv),
				TerminationMessagePolicy: v1.TerminationMessageFallbackToLogsOnError,
				VolumeMounts: []v1.VolumeMount{
					{
						Name:      "buildworkdir",
						MountPath: buildutil.BuildWorkDirMount,
					},
				},
				ImagePullPolicy: v1.PullIfNotPresent,
				Resources:       build.Spec.Resources,
			},
		)

		if build.Spec.CompletionDeadlineSeconds != nil {
			assembly.Spec.ActiveDeadlineSeconds = build.Spec.CompletionDeadlineSeconds
		}

		setOwnerReference(assembly, build)
		setupDockerSocket(assembly)
		setupCrioSocket(assembly)
		setupDockerSecrets(assembly, &assembly.Spec.Containers[0], build.Spec.Output.PushSecret, strategy.PullSecret, build.Spec.Source.Images)
		// For any secrets the user wants to reference from their Assemble script or Dockerfile, mount those
		// secrets into the main container.  The main container includes logic to copy them from the mounted
		// location into the working directory.
		// TODO: consider moving this into the git-clone container and doing the secret copying there instead.
		setupInputSecrets(assembly, &assembly.Spec.Containers[0], build.Spec.Source.Secrets)
	*/
	assembly := &v1.Assembly{}
	return assembly, nil
}
