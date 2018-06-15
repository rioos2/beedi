/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	docker "github.com/fsouza/go-dockerclient"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api/legacyscheme"
	"gitlab.com/rioos/beedi/pkg/bucket"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	smtmgr "gitlab.com/rioos/beedi/pkg/nodelet/builder/blockchain"
	utilio "gitlab.com/rioos/beedi/pkg/util/io"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"

	// s2iapi "gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/api"
	s2igit "gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/scm/git"

	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	buildapiv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/build/git"
	buildutil "gitlab.com/rioos/beedi/pkg/build/util"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	buildclientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
	bld "gitlab.com/rioos/beedi/pkg/nodelet/builder"
	// blc "gitlab.com/rioos/beedi/pkg/nodelet/builder/blockchain"
	"gitlab.com/rioos/beedi/pkg/nodelet/builder/cmd/scmauth"
	"gitlab.com/rioos/beedi/pkg/nodelet/builder/timing"
	builderutil "gitlab.com/rioos/beedi/pkg/nodelet/builder/util"
	"gitlab.com/rioos/beedi/pkg/version"
)

type BuilderInterface interface {
	Build(build *buildapiv1.Build) error
}

func NewDockerBuilder(
	sourceSecretDir string,
	dockerClient *docker.Client,
	dockerEndpoint string,
	buildsClient buildclientv1.BuildInterface,
	aranClient clientset.Interface,
	bucketManager bucket.Manager,
) BuilderInterface {
	cgLimits, _ := bld.GetCGroupLimits()
	// if err != nil {
	// 	return nil, fmt.Errorf("failed to retrieve cgroup limits: %v", err)
	// }
	glog.V(4).Infof("Running build with cgroup limits: %#v", *cgLimits)

	fwb := bld.NewFWBuilder(dockerClient, dockerEndpoint, buildsClient, cgLimits)
	multibuilder := []bld.MulitiBuilderInterface{
		smtmgr.NewSmartContract(aranClient, bucketManager),
		fwb,
	}

	fab := bld.NewFabricBuilder(aranClient, buildsClient, multibuilder)
	dbuilder := bld.NewDockerBuilder(dockerClient, buildsClient, cgLimits)
	builders := map[buildapiv1.BuildStrategyType]builder{
		buildapiv1.DockerBuildStrategyType: dockerBuilder{dbuilder},
		buildapiv1.SourceBuildStrategyType: s2iBuilder{fwb},
		buildapiv1.CustomBuildStrategyType: dockerBuilder{dbuilder},
		buildapiv1.FabricBuildStrategyType: fabricBuilder{fab},
	}

	return &Builder{
		config: &builderConfig{
			sourceSecretDir: sourceSecretDir,
			dockerClient:    dockerClient,
			dockerEndpoint:  dockerEndpoint,
			buildsClient:    buildsClient,
			aranClient:      aranClient,
			builders:        builders,
		},
	}
}

type Builder struct {
	config *builderConfig
}

type builder interface {
	Build(build *buildapiv1.Build) error
}

type builderConfig struct {
	out             io.Writer
	sourceSecretDir string
	dockerClient    *docker.Client
	dockerEndpoint  string
	buildsClient    buildclientv1.BuildInterface
	aranClient      clientset.Interface
	builders        map[buildapiv1.BuildStrategyType]builder
}

func newBuilderConfigFromEnvironment(out io.Writer, needsDocker bool) (*builderConfig, *buildapiv1.Build, error) {
	cfg := &builderConfig{}
	var err error

	cfg.out = out

	buildStr := os.Getenv("BUILD")

	build := &buildapiv1.Build{}

	obj, groupVersionKind, err := legacyscheme.Codecs.UniversalDecoder().Decode([]byte(buildStr), nil, build)
	if err != nil {
		return nil, build, fmt.Errorf("unable to parse build string: %v", err)
	}
	ok := false
	build, ok = obj.(*buildapiv1.Build)
	if !ok {
		return nil, build, fmt.Errorf("build string %s is not a build: %#v", buildStr, obj)
	}
	if glog.V(4) {
		redactedBuild := buildutil.SafeForLoggingBuild(build)
		if err != nil {
			return nil, build, fmt.Errorf("unable to strip proxy credentials from build: %v", err)
		}
		bytes, err := runtime.Encode(legacyscheme.Codecs.LegacyCodec(groupVersionKind.GroupVersion()), redactedBuild)
		if err != nil {
			return nil, build, fmt.Errorf("unable to serialize build: %v", err)
		}
		glog.V(4).Infof("redacted build: %v", string(bytes))
	}

	masterVersion := os.Getenv(builderutil.OriginVersion)
	thisVersion := version.Get().String()
	if len(masterVersion) != 0 && masterVersion != thisVersion {
		glog.V(3).Infof("warning: RIOOS server version %q differs from this image %q\n", masterVersion, thisVersion)
	} else {
		glog.V(4).Infof("Master version %q, Builder version %q", masterVersion, thisVersion)
	}

	// sourceSecretsDir (SOURCE_SECRET_PATH)
	cfg.sourceSecretDir = os.Getenv("SOURCE_SECRET_PATH")

	if needsDocker {
		// dockerClient and dockerEndpoint (DOCKER_HOST)
		// usually not set, defaults to docker socket
		cfg.dockerClient, cfg.dockerEndpoint, err = bld.GetDockerClient()
		if err != nil {
			return nil, build, fmt.Errorf("no Docker configuration defined: %v", err)
		}
	}

	clientConfig, err := restclient.InClusterConfig()
	if err != nil {
		return nil, build, fmt.Errorf("cannot connect to the server: %v", err)
	}
	buildsClient, err := buildclientv1.NewForConfig(clientConfig)
	if err != nil {
		return nil, build, fmt.Errorf("failed to get client: %v", err)
	}
	cfg.buildsClient = buildsClient.Builds()

	return cfg, build, nil
}

func (c *builderConfig) sourceSecretPath(name string) string {
	return filepath.Join(c.sourceSecretDir, name)
}

func (c *builderConfig) setupGitEnvironment(build *buildapiv1.Build) (string, []string, error) {
	// For now, we only handle git. If not specified, we're done
	gitSource := build.Spec.Source.Git

	sourceSecret := build.Spec.Source.SourceSecret

	if gitSource == nil || sourceSecret == "" {
		return "", []string{}, nil
	}

	secretDir := c.sourceSecretPath(build.Name)
	gitEnv := []string{"GIT_ASKPASS=true"}
	// If a source secret is present, set it up and add its environment variables
	if sourceSecret != "" {
		// TODO: this should be refactored to let each source type manage which secrets
		// it accepts
		sourceURL, err := s2igit.Parse(gitSource.URI)
		if err != nil {
			return "", nil, fmt.Errorf("Cannot parse git URL: %s", gitSource.URI)
		}
		scmAuths := scmauth.GitAuths(sourceURL)
		secretsEnv, overrideURL, err := scmAuths.Setup(secretDir)
		if err != nil {
			return c.sourceSecretDir, nil, fmt.Errorf("Cannot read from the git secret file (%s): %v", secretDir, err)
		}
		if overrideURL != nil {
			gitSource.URI = overrideURL.String()
		}
		gitEnv = append(gitEnv, secretsEnv...)
	}
	if gitSource.HTTPProxy != nil && len(*gitSource.HTTPProxy) > 0 {
		gitEnv = append(gitEnv, fmt.Sprintf("HTTP_PROXY=%s", *gitSource.HTTPProxy))
		gitEnv = append(gitEnv, fmt.Sprintf("http_proxy=%s", *gitSource.HTTPProxy))
	}
	if gitSource.HTTPSProxy != nil && len(*gitSource.HTTPSProxy) > 0 {
		gitEnv = append(gitEnv, fmt.Sprintf("HTTPS_PROXY=%s", *gitSource.HTTPSProxy))
		gitEnv = append(gitEnv, fmt.Sprintf("https_proxy=%s", *gitSource.HTTPSProxy))
	}
	if gitSource.NoProxy != nil && len(*gitSource.NoProxy) > 0 {
		gitEnv = append(gitEnv, fmt.Sprintf("NO_PROXY=%s", *gitSource.NoProxy))
		gitEnv = append(gitEnv, fmt.Sprintf("no_proxy=%s", *gitSource.NoProxy))
	}
	return secretDir, bld.MergeEnv(os.Environ(), gitEnv), nil
}

// clone is responsible for cloning the source referenced in the buildconfig
func (c *builderConfig) clone(build *buildapiv1.Build) error {
	ctx := timing.NewContext(context.Background())
	var sourceRev *buildapiv1.SourceRevision
	defer func() {
		build.Status.Stages = timing.GetStages(ctx)
		bld.HandleBuildStatusUpdate(build, c.buildsClient, sourceRev)
	}()
	secretTmpDir, gitEnv, err := c.setupGitEnvironment(build)
	if err != nil {
		return err
	}
	defer os.RemoveAll(secretTmpDir)

	gitClient := git.NewRepositoryWithEnv(gitEnv)

	buildDir := buildutil.GetBuildSourcePath(build.Name)
	sourceInfo, err := bld.GitClone(ctx, gitClient, build.Spec.Source.Git, build.Spec.Revision, buildDir)
	if err != nil {
		build.Status.Phase = buildapiv1.BuildPhaseFailed
		build.Status.Reason = buildapiv1.StatusReasonFetchSourceFailed
		build.Status.Message = builderutil.StatusMessageFetchSourceFailed
		return err
	}

	if sourceInfo != nil {
		sourceRev = bld.GetSourceRevision(build, sourceInfo)
	}

	err = bld.ExtractInputBinary(os.Stdin, build.Spec.Source.Binary, buildDir)
	if err != nil {
		build.Status.Phase = buildapiv1.BuildPhaseFailed
		build.Status.Reason = buildapiv1.StatusReasonFetchSourceFailed
		build.Status.Message = builderutil.StatusMessageFetchSourceFailed
		return err
	}

	if len(build.Spec.Source.ContextDir) > 0 {
		if _, err := os.Stat(filepath.Join(buildDir, build.Spec.Source.ContextDir)); os.IsNotExist(err) {
			err = fmt.Errorf("provided context directory does not exist: %s", build.Spec.Source.ContextDir)
			build.Status.Phase = buildapiv1.BuildPhaseFailed
			build.Status.Reason = buildapiv1.StatusReasonInvalidContextDirectory
			build.Status.Message = builderutil.StatusMessageInvalidContextDirectory
			return err
		}
	}

	return nil
}

func (c *builderConfig) extractImageContent(build *buildapiv1.Build) error {
	ctx := timing.NewContext(context.Background())
	defer func() {
		build.Status.Stages = timing.GetStages(ctx)
		bld.HandleBuildStatusUpdate(build, c.buildsClient, nil)
	}()

	buildDir := buildutil.GetBuildSourcePath(build.Name)
	return bld.ExtractImageContent(ctx, c.dockerClient, buildDir, build)
}

func (c *Builder) Build(newbuild *buildapiv1.Build) error {
	var br builder
	if newbuild == nil {
		return fmt.Errorf("connot process with build data nil")
	}

	builderType := newbuild.GetBuildStrategyType()
	if b, ok := c.config.builders[builderType]; ok {
		br = b
	} else {
		return fmt.Errorf("Unknown build strategy (%s) for the build %s , supported strategy [%s]. Refer %s", builderType, newbuild.Name, buildapiv1.SupportedBuildStrategies, apihelpers.RioOSAdminReferenceURL)
	}

	if err := c.config.setupGitSecret(newbuild); err != nil {
		return err
	}

	if err := c.config.clone(newbuild); err != nil {
		return err
	}

	return c.config.execute(br, newbuild)
}

func (c *builderConfig) setupGitSecret(build *buildapiv1.Build) error {
	gitSource := build.Spec.Source.Git
	sourceSecret := build.Spec.Source.SourceSecret
	sourceDir := c.sourceSecretPath(build.Name)

	if gitSource == nil || sourceSecret == "" {
		return nil
	}
	// If a source secret is present, set it up secret files
	if sourceSecret != "" {
		secret, err := c.aranClient.CoreV1().Secrets("").Get(sourceSecret, metav1.GetOptions{})
		if err != nil {
			return err
		}
		writer := utilio.NewWriter()
		switch secret.Data[buildapiv1.RioOSGitSourceSecret] {
		case buildapiv1.GIT_SSH:
			err = writer.WriteFile(filepath.Join(sourceDir, buildapiv1.SSHPrivateKeyMethodName), []byte(secret.Data[buildapiv1.RioOSGitClonePrivateKey]), 0644)
		case buildapiv1.GIT_PASSWORD:
			err = writer.WriteFile(filepath.Join(sourceDir, buildapiv1.UsernameSecret), []byte(secret.Data[buildapiv1.RioOSGitClonePassword]), 0644)
			err = writer.WriteFile(filepath.Join(sourceDir, buildapiv1.PasswordSecret), []byte(secret.Data[buildapiv1.RioOSGitCloneUsername]), 0644)
			if err != nil {
				return fmt.Errorf("Failed to write temporary secret file (%s): err %v", gitSource.URI, err)
			}
		default:
			err = fmt.Errorf("Unknown git credential (%s), supported are [%s]. Refer %s",
				secret.Data[buildapiv1.RioOSGitSourceSecret],
				strings.Join([]string{buildapiv1.GIT_TOKEN, buildapiv1.GIT_PASSWORD}, ", "),
				apihelpers.RioOSDefaultIntallManager)
			return err
		}
	}
	return nil
}

// execute is responsible for running a build
func (c *builderConfig) execute(b builder, build *buildapiv1.Build) error {
	if err := b.Build(build); err != nil {
		return fmt.Errorf("build error: %v", err)
	}

	if build.Spec.Output.To == nil || len(build.Spec.Output.To.Name) == 0 {
		fmt.Fprintf(c.out, "Build complete, no image push requested\n")
	}

	return nil
}

type dockerBuilder struct {
	builder BuilderInterface
}

// Build starts a Docker build.
func (d dockerBuilder) Build(build *buildapiv1.Build) error {
	return d.builder.Build(build)
}

type s2iBuilder struct {
	builder BuilderInterface
}

// Build starts an S2I build.
func (s s2iBuilder) Build(build *buildapiv1.Build) error {
	return s.builder.Build(build)
}

type fabricBuilder struct {
	builder BuilderInterface
}

// Build starts a Docker build.
func (f fabricBuilder) Build(build *buildapiv1.Build) error {
	return f.builder.Build(build)
}

func runBuild(out io.Writer, builder builder) error {
	cfg, build, err := newBuilderConfigFromEnvironment(out, true)
	if err != nil {
		return err
	}
	return cfg.execute(builder, build)
}

// RunDockerBuild creates a docker builder and runs its build
func RunDockerBuild(out io.Writer) error {
	return runBuild(out, dockerBuilder{})
}

// RunS2IBuild creates a S2I builder and runs its build
func RunS2IBuild(out io.Writer) error {
	return runBuild(out, s2iBuilder{})
}

// RunGitClone performs a git clone using the build defined in the environment
func RunGitClone(out io.Writer) error {
	cfg, build, err := newBuilderConfigFromEnvironment(out, false)
	if err != nil {
		return err
	}
	return cfg.clone(build)
}

// RunManageDockerfile manipulates the dockerfile for docker builds.
// It will write the inline dockerfile to the working directory (possibly
// overwriting an existing dockerfile) and then update the dockerfile
// in the working directory (accounting for contextdir+dockerfilepath)
// with new FROM image information based on the imagestream/imagetrigger
// and also adds some env and label values to the dockerfile based on
// the build information.
func RunManageDockerfile(out io.Writer) error {
	_, build, err := newBuilderConfigFromEnvironment(out, false)
	if err != nil {
		return err
	}
	return bld.ManageDockerfile(buildutil.GetBuildSourcePath(build.Name), build)
}

// RunExtractImageContent extracts files from existing images
// into the build working directory.
func RunExtractImageContent(out io.Writer) error {
	cfg, build, err := newBuilderConfigFromEnvironment(out, true)
	if err != nil {
		return err
	}
	return cfg.extractImageContent(build)
}
