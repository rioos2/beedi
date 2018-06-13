/* Copyright (c) 2018 Rio Advancement Inc. */

package planfactory

import (
	"fmt"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	clientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

const (
	// Interval of synchronizing plan status from apiserver
	planSyncPeriod             = 30 * time.Second
	BurstReplicpc              = 500
	statusUpdateRetries        = 1
	DefaultFreeStorageSizeInMB = 10240
)

type PlanController struct {
	aranClient       clientset.Interface
	syncHandler      func(afKey string) error
	eventRecorder    record.EventRecorder
	planLister       corelisters.PlanLister
	planListerSynced cache.InformerSyncedMap
	queue            workqueue.RateLimitingInterface
}

func NewPlanController(
	planInformer coreinformers.PlanInformer,
	aranClient clientset.Interface,
) (*PlanController, error) {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&clientv1.EventSinkImpl{Interface: clientv1.New(aranClient.Core().RESTClient()).Events("")})

	pc := &PlanController{
		aranClient: aranClient,
		queue:      workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(10*time.Second, 1*time.Minute), "planfactory"),
	}

	planInformer.Informer().AddEventHandlerWithResyncPeriod(cache.ResourceEventHandlerFuncs{
		AddFunc:    pc.enqueuePlan,
		UpdateFunc: pc.updatePlan,
		DeleteFunc: pc.enqueuePlan,
	}, planSyncPeriod)
	pc.planLister = planInformer.Lister()
	pc.planListerSynced = map[string]cache.InformerSynced{
		"plan-factory": planInformer.Informer().HasSynced,
	}

	pc.syncHandler = pc.syncPlan
	return pc, nil
}

// Run begins watching and syncing.
func (pc *PlanController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer pc.queue.ShutDown()

	glog.Infof("Starting planfactory controller")
	defer glog.Infof("Shutting down planfactory controller")

	if !controller.WaitForCacheSyncMap("plan", stopCh, pc.planListerSynced) {
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(pc.worker, time.Second, stopCh)
	}

	<-stopCh
}

func (pc *PlanController) updatePlan(old, cur interface{}) {
	pc.enqueuePlan(cur)
}

func (pc *PlanController) enqueuePlan(obj interface{}) {
	plan, ok := obj.(*corev1.PlanFactory)
	if !ok {
		utilruntime.HandleError(fmt.Errorf("Couldn't change to plan object %+v", obj))
		return
	}
	pc.queue.Add(plan.ImageName())
}

func (pc *PlanController) worker() {
	for pc.processNextWorkItem() {
	}
}

func (pc *PlanController) processNextWorkItem() bool {
	key, quit := pc.queue.Get()
	if quit {
		return false
	}
	defer pc.queue.Done(key)

	err := pc.syncHandler(key.(string))
	if err == nil {
		pc.queue.Forget(key)
		return true
	}

	utilruntime.HandleError(fmt.Errorf("Sync %q failed with %v", key, err))
	pc.queue.AddRateLimited(key)

	return true
}

func (pc *PlanController) getPlan(key string) (*corev1.PlanFactory, error) {
	glog.V(4).Infof("Get planfactory (%s) from lister", key)
	plans, err := pc.planLister.Plans("").List(labels.Everything())
	if err != nil {
		return nil, err
	}
	for _, plan := range plans {
		if plan.ImageName() == key {
			return plan, nil
		}
	}
	return nil, fmt.Errorf("PlanFactory not found (%s)", key)
}

func (pc *PlanController) syncPlan(key string) error {
	startTime := time.Now()
	job := &jobv1.Job{}
	defer func() {
		glog.V(4).Infof("Finished syncing planfactory %q (%v)", key, time.Now().Sub(startTime))
	}()

	plans, err := pc.getPlan(key)
	if err != nil {
		return err
	}
	glog.V(4).Infof("Finished syncing plan factory %v", plans)

	serviceAccountName := pc.aranClient.JobV1().RESTClient().SystemServiceAccountName()
	for _, plan := range plans.Plans {
		switch plan.Status.Phase {

		case corev1.PlanSyncPending:
			storageIds, err := pc.filterStorages(plans)
			if err != nil || len(storageIds) <= 0 {
				return fmt.Errorf("Unready storage, plan can't be scheduled: %v ", err)
			}
			for _, storageId := range storageIds {
				job = pc.newPlanJob(storageId, plans, jobv1.ActionDeploy)
				job, erro := pc.aranClient.JobV1().Jobs().SyncJobCreate(job, serviceAccountName)
				if erro != nil {
					glog.V(1).Infof("Failed to create sync job: %v/%v", job.Name, job.Status.Phase)
					return erro
				}
				glog.V(1).Infof("PlanFactory job action (%s/%v) created successfully for planfactory (%s)", job.Id, job.Spec.Action, plan.Name)
				plan.Status.Phase = corev1.PlanJobInitialized
				plan, err := pc.aranClient.CoreV1().Plans().UpdateStatus(plans)
				if err != nil {
					return fmt.Errorf("Failed to update plan status", err)
				}
				glog.V(1).Infof("PlanFactory status successfully updated ", plan.Id)
			}

		default:
			glog.Infof("Skip process planfactory for unknown state : %v/%v", plan.Name, plan.Status.Phase)
			return nil
		}
	}

	return nil
}

func (pc *PlanController) listStorage() (*sv1.StorageList, error) {
	return pc.aranClient.StorageV1().Storages().List(metav1.ListOptions{})
}

func (pc *PlanController) listPoolsByConnector(cid string) (*sv1.StoragePoolList, error) {
	return pc.aranClient.StorageV1().StoragePools().List(cid) // , metav1.ListOptions{}
}

func (pc *PlanController) filterStorages(plan *corev1.PlanFactory) ([]string, error) {
	stgs := []string{}
	storageList, err := pc.listStorage()
	if err != nil {
		return stgs, nil
	}
	for _, item := range storageList.Items {
		if item.IsReady() {
			stgs = append(stgs, item.Id)
		}
	}
	return stgs, nil
}

func (pc *PlanController) affinityCheckOK(plan *corev1.PlanFactory, stg *sv1.Storage) bool {
	stgSize := stg.TotalFreeSizeMB()
	if DefaultFreeStorageSizeInMB < stgSize {
		return true
	}
	// have to check affinity
	return false
}

func (pc *PlanController) newPlanJob(nodeId string, plan *corev1.PlanFactory, action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta:   apihelpers.TypeMeta(jobv1.Job{}),
		ObjectMeta: apihelpers.FormObjectMeta(plan, plan.Id, apihelpers.ConcatRandonString(plan.Name, 5)),
		Spec: &jobv1.Spec{
			Group:  jobv1.PlanJob,
			Action: action,
			NodeID: nodeId,
		},
		Status: &jobv1.JobStatus{
			Phase:   jobv1.JobPending,
			Message: fmt.Sprintf("New plan job is initialzing for (%s)", plan.Name),
			Conditions: []jobv1.JobCondition{
				{
					Type:   "",
					Status: "",
				},
			},
		},
	}
}
