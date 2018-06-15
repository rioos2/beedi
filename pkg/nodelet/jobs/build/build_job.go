/*Copyright (c) 2018 Rio Advancement Inc.*/

package build

import (
	"fmt"
	"time"

	docker "github.com/fsouza/go-dockerclient"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	buildv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/bucket"
	"gitlab.com/rioos/beedi/pkg/client/clientset"

	buildclientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
	builderclient "gitlab.com/rioos/beedi/pkg/nodelet/builder/cmd"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)

var buildJob chan nodetypes.JobUpdate

func init() {
	buildJob = make(chan nodetypes.JobUpdate, 50)
}

const (
	// Realistic value of the burstReplica field for the replica set manager based off
	// performance requirements for rioos 2.0.
	BurstReplicas = 500

	// The number of times we retry updating a Deployment job's status.
	statusUpdateRetries = 1

	defaultBuilder = "docker"
)

type handlerFunc func(id string) error

// BuildJob is responsible for actually launch a VM/container
type BuildJob struct {
	aranClient clientset.Interface

	runtimes map[string]builderclient.BuilderInterface

	nodeID string

	nodeIP string

	sourceSecretDir string

	dockerClient *docker.Client

	dockerEndpoint string

	buildsClient buildclientv1.BuildInterface

	actionHandlers map[v1.ActionType]handlerFunc
	bucketManager  bucket.Manager
	// job Controllers that need to be synced
	queue <-chan nodetypes.JobUpdate
}

func NewBuildJob(
	aranClient clientset.Interface,
	dockerEndpoint string,
	sourceSecretDir string,
	bucketManager bucket.Manager,
) (jobs.JobInterface, error) {
	glog.V(4).Infof("initializing  build job controller")
	buildsClient := aranClient.BuildV1().Builds()
	dockerClient, err := docker.NewClient(dockerEndpoint)
	if err != nil {
		return nil, err
	}
	bj := &BuildJob{
		queue:           buildJob,
		sourceSecretDir: sourceSecretDir,
		dockerClient:    dockerClient,
		dockerEndpoint:  dockerEndpoint,
		buildsClient:    buildsClient,
		aranClient:      aranClient,
		bucketManager:   bucketManager,
	}
	bj.runtimes = map[string]builderclient.BuilderInterface{
		buildv1.DefaultBuilder: builderclient.NewDockerBuilder(sourceSecretDir,
			bj.dockerClient,
			dockerEndpoint,
			buildsClient,
			aranClient,
			bj.bucketManager),
	}
	bj.actionHandlers = map[v1.ActionType]handlerFunc{
		v1.ActionCreate: bj.handleNewBuild,
		v1.ActionDelete: bj.handleDeleteBuild,
	}

	return bj, nil
}

// Run begins watching and syncing.
func (bj *BuildJob) Run(stopCh <-chan struct{}, nodeID, nodeIP string) {
	defer utilruntime.HandleCrash()
	// defer Close(bj.queue)

	glog.Infof("Starting build Job watch for the node %s", nodeID)

	defer glog.Infof("Shutting down Build Job")

	bj.nodeID = nodeID
	bj.nodeIP = nodeIP
	//watch channel and if any data received then send to worker

	glog.Infof("Starting storage pool server")

	go wait.Until(bj.SyncJob, time.Second, stopCh)

	<-stopCh
}

func (bj *BuildJob) SyncJob() {
	for updates := range bj.queue {
		glog.V(4).Infof("Build worker (%s) received [%d] jobs ", bj.nodeID, len(updates.Jobs))
		for _, job := range updates.Jobs {
			glog.V(4).Infof("Build worker job receives a job (%v) with action (%v)", job.Spec.Group, job.Spec.Action)
			switch {
			case job.Status.Phase == v1.JobPending:
				go bj.serve(job)
			default:
				glog.V(4).Infof("Unable to process job (%s) phase %v", job.Id, job.Status.Phase)
			}
		}
	}
}

func (bj *BuildJob) ReSyncJobs(job nodetypes.JobUpdate) error {
	return fmt.Errorf("Not yet implemented")
}

func (bj *BuildJob) FindPluginByType(builder string) (builderclient.BuilderInterface, error) {
	if runtime, found := bj.runtimes[builder]; found {
		return runtime, nil
	}
	return nil, fmt.Errorf("could not find %v builder server or not registers ", builder)
}

func (bj *BuildJob) SyncJobs(jobs nodetypes.JobUpdate) {
	glog.V(4).Infof("build job controller received %d jobs", len(jobs.Jobs))
	buildJob <- jobs
}

func (bj *BuildJob) handleNewBuild(id string) error {
	build, err := bj.getBuild(id)
	if err != nil {
		return err
	}

	cond := &buildv1.BuildCondition{
		Type:    buildv1.BuildImageReady,
		Message: "Build initializing",
		Status:  buildv1.ConditionFalse,
	}

	glog.V(4).Infof("Build :%#v", build)
	switch defaultBuilder {
	case "docker":
		provisioner, perr := bj.FindPluginByType(defaultBuilder)
		if perr != nil {
			return perr
		}

		err = provisioner.Build(build)
		if err != nil {
			build.Status.Phase = buildv1.BuildPhaseFailed
			cond.Status = buildv1.ConditionTrue
			cond.Message = err.Error()
			glog.V(4).Infof("Docker image build (%s) failed : %v", build.Name, err)

		} else {
			build.Status.Phase = buildv1.BuildPhaseComplete
			cond.Status = buildv1.ConditionTrue
			glog.V(4).Infof("Build %v image created Successfully ", build.Name)
		}
	case "blockchain":
		return fmt.Errorf("not yet implemented")
	default:
		return fmt.Errorf("Unknown builder type %s", defaultBuilder)
	}

	if erro := bj.updateBuildStatus(build, cond); erro != nil {
		glog.V(4).Infof("Failed to update build %s status %v : %v", build.Name, build.Status.Phase, erro)
	}
	if err != nil {
		return err
	}
	err = bj.CreateImageMark(build)
	if err != nil {
		glog.V(4).Infof("Failed to create ImageMark build %s status %v : %v", build.Name, err)
		return err
	}

	return err
}

func (bc *BuildJob) toDockerImage(image *docker.Image) buildv1.Image {
	img := buildv1.Image{
		Name:              image.ID,
		Size:              image.Size,
		VirtualSize:       image.VirtualSize,
		DockerImageLayers: &[]buildv1.ImageLayer{{Type: image.RootFS.Type, Layers: image.RootFS.Layers}},
	}
	return img
}

func (bj *BuildJob) CreateImageMark(build *buildv1.Build) error {
	image, err := bj.dockerClient.InspectImage(build.Spec.Output.To.Name)
	if err != nil {
		glog.V(4).Infof("Failed to create ImageMark for build %s status %v : %v", build.Name, err)
		return err
	}

	imk := &buildv1.ImageMark{
		TypeMeta:   apihelpers.TypeMeta(&buildv1.ImageMark{}),
		ObjectMeta: apihelpers.FormObjectMeta(build, build.Id, apihelpers.ConcatRandonString(build.Name, 5)),
		Image:      bj.toDockerImage(image),
		Tag:        build.TagReference(),
	}

	_, err = bj.aranClient.BuildV1().ImageMarks("").Create(imk)
	return err
}

func (bj *BuildJob) handleDeleteBuild(id string) error {
	return nil
}

func (bj *BuildJob) serve(job *v1.Job) {
	var err error
	action := job.Spec.Action
	ref, _ := job.Ref()

	switch action {
	case v1.ActionCreate, v1.ActionDelete:
		fn, ok := bj.actionHandlers[action]
		if !ok {
			glog.V(4).Infof("action not initialized : %v", action)
			return
		}
		if err = fn(ref); err != nil {
			glog.V(4).Infof("error on process build(%v) job (%v) action (%v) : ERROR : %v", ref, job.Id, action, err)
		}
	default:
		err = fmt.Errorf("unsupported action (%v)", action)
	}

	if err != nil {
		job.Status.Phase = v1.JobFailed
		job.Status.Reason = err.Error()
		glog.V(4).Infof("error on process build(%v) job (%v) action (%v) : ERROR : %v", ref, job.Id, action, err)
	} else {
		job.Status.Phase = v1.JobDone
	}

	if err := bj.updateJobStatus(job); err != nil {
		glog.V(4).Infof("failed update job (%s) from informer chache : %v", job.Id, err)
	}
}

func (bj *BuildJob) updateJobStatus(job *v1.Job) error {
	_, err := bj.aranClient.JobV1().Jobs().UpdateStatus(job)
	if err != nil {
		return err
	}
	return nil
}

func (bj *BuildJob) getBuild(id string) (*buildv1.Build, error) {
	return bj.aranClient.BuildV1().Builds().Get(id)
}

func (bj *BuildJob) getBuildConfig(id string) (*buildv1.BuildConfig, error) {
	return bj.aranClient.BuildV1().BuildConfigs().Get(id)
}

func (bj *BuildJob) updateBuild(build *buildv1.Build) error {
	_, err := bj.aranClient.BuildV1().Builds().Update(build)
	return err
}

func (bj *BuildJob) updateBuildStatus(build *buildv1.Build, cond *buildv1.BuildCondition) error {
	if cond != nil {
		build.RemoveCondition(cond.Type)
		cond.LastTransitionTime = metav1.Now().Format(time.RFC3339)
		cond.LastProbeTime = metav1.Now().Format(time.RFC3339)
		build.Status.Conditions = append(build.Status.Conditions, *cond)
	}
	// TODO UpdateStatus
	_, err := bj.aranClient.BuildV1().Builds().Update(build)
	return err
}
