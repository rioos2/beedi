/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package v1

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// defaultCpu throttle value is 100%
	defaultThrottle = 100
	emptySize       = "0 GiB"
	unitParseRegex  = "^([+-]?[0-9.]+)([eEinumkKMGTP]*[-+]?[0-9]*)$"
)

var (
	unitParse = regexp.MustCompile(unitParseRegex)
)

// Returns the CPU limit if specified.
func (asm *Assembly) Cpu() string {
	af := asm.getFactory()
	if af != nil {
		return af.CPU()
	}
	return "0"
}

// Returns the Memory limit if specified.
func (asm *Assembly) Memory() string {
	af := asm.getFactory()
	if af != nil {
		return af.Memory()
	}
	return emptySize
}

func (asm *Assembly) CpuShares() int {
	af := asm.getFactory()
	if af != nil {
		return af.CpuShares()
	}
	return 0
}

func (asm *Assembly) CpuMilliValue() int64 {
	af := asm.getFactory()
	if af != nil {
		return af.CpuMilliValue()
	}
	return 0
}

func (af *AssemblyFactory) CpuMilliValue() int64 {
	// TODO: get from assemblyfactory
	throttle := defaultThrottle
	return int64(af.CpuShares()*(throttle/100)) * int64(1000)
}

func (asm *Assembly) Storage() string {
	af := asm.getFactory()
	if af != nil {
		return af.Storage()
	}
	return emptySize
}

func (asm *Assembly) GetImageName() string {
	af := asm.getFactory()
	if af != nil {
		return af.ImageName()
	}
	return ""
}

func (asm *Assembly) DiskDriver() string {
	af := asm.getFactory()
	if af != nil {
		return af.diskDriver()
	}
	return ""
}

func (asm *Assembly) GetImageNameWithExtension() string {
	af := asm.getFactory()
	if af != nil {
		return af.ImageNameWithExtension()
	}
	return ""
}

// Build the assembly full name from assembly name and domain.
func BuildAssemblyFullName(name, domain string) string {
	return name + "-" + domain
}

func (asm *Assembly) factoryOk() bool {
	return (asm.Spec != nil && asm.Spec.AssemblyFactory != nil)
}

func (asm *Assembly) GetFactory() *AssemblyFactory {
	return asm.getFactory()
}

func (asm *Assembly) getFactory() *AssemblyFactory {
	if asm.factoryOk() {
		return asm.Spec.AssemblyFactory
	}
	return &AssemblyFactory{}
}

func (asm *Assembly) Region() string {
	return asm.ClusterName
}

func (asm *Assembly) IsConditionTrue(ctype AssemblyConditionType) bool {
	conds := asm.Status.Conditions
	for _, cond := range conds {
		if cond.ConditionType == ctype && cond.Status == ConditionTrue {
			return true
		}
	}
	return false
}

// Check is all the deployment conditions are ok
func (a *Assembly) IsDeploymentConditionsTrue() bool {
	for _, condition := range DeploymentSuccessConditions {
		if !a.IsConditionTrue(condition) {
			return false
		}
	}
	return true
}

// Check is all the deployment conditions are not ok
func (a *Assembly) IsDeploymentConditionsFalse() bool {
	for _, condition := range DeploymentSuccessConditions {
		if a.IsConditionTrue(condition) {
			return false
		}
	}
	return true
}

func (asm *Assembly) ContainerImageName() string {
	af := asm.getFactory()
	if af != nil {
		return af.ContainerImageName()
	}
	return ""
}

func (asm *Assembly) InstanceID() string {
	return asm.Metadata[RioosInstanceID]
}

func (af *AssemblyFactory) Region() string {
	return af.ClusterName
}

func (asm *Assembly) Endpoints() Endpoints {
	if asm.Spec != nil {
		return asm.Spec.Endpoints
	}
	return Endpoints{}
}

func (asm *Assembly) provisionName() string {
	af := asm.getFactory()
	if af != nil {
		return af.provisionName()
	}
	return ""
}

func (asm *Assembly) IsContainer() bool {
	af := asm.getFactory()
	if af != nil {
		return af.IsContainer()
	}
	return false
}

func (asm *Assembly) IsMachine() bool {
	af := asm.getFactory()
	if af != nil {
		return af.IsMachine()
	}
	return false
}

func (asm *Assembly) IsTemplate() bool {
	af := asm.getFactory()
	if af != nil {
		return af.isTemplate()
	}
	return false
}

func (asm *Assembly) IsBlockChain() bool {
	af := asm.getFactory()
	if af != nil {
		return af.isBlockChain()
	}
	return false
}

func (asm *Assembly) ProvisionerType() string {
	// have to check provider engine type also
	switch {
	case asm.IsTemplate():
		return "template"
	case asm.IsContainer():
		return "container"
	case asm.IsMachine():
		return apihelpers.DigitalCloud
	case asm.IsBlockChain():
		return "blockchain"
	default:
		return asm.provisionName()
	}
}

func (a *Assembly) GetFullName() string {
	if a.Namespace == "" {
		return a.Namespace
	}
	return a.Namespace + "/" + a.Name
}

func (asm *Assembly) InstanceType() string {
	// have to check provider engine type also
	switch {
	case asm.IsContainer():
		return "docker:container"
	case asm.IsMachine():
		return "libvirt:virtualmachine"
	case asm.IsBlockChain():
		return "blockchain"
	default:
		return asm.provisionName()
	}
}

func (a *Assembly) ParentId() string {
	return a.OwnerID("AssemblyFactory")
}

func (s *Service) ParentId() string {
	return s.OwnerID("AssemblyFactory")
}

func (s *Assembly) OwnerID(kind string) string {
	_, uid := apihelpers.GetOwnerReference(s, kind)
	return uid
}

func (s *Service) OwnerID(kind string) string {
	_, uid := apihelpers.GetOwnerReference(s, kind)
	return uid
}

func (a *Assembly) Resources() (result map[string]string) {
	af := a.getFactory()
	if af != nil {
		result = af.Resources
		return
	}
	return
}

func (a *Assembly) GetNodeID() string {
	return a.Metadata[RioosAssemblyNode]
}

func (a *Assembly) Volumes() []Volume {
	if a.Spec != nil {
		return a.Spec.Volumes
	}
	return []Volume{}
}

func (a *Assembly) SecretId() string {
	af := a.getFactory()
	if af != nil {
		return af.Secret.Id
	}
	return ""
}

func (a *Assembly) GetPlanEnvironments() (envs map[string]Environment) {
	plan := a.GetPlan()
	envs = plan.Environments
	return envs
}

func (a *Assembly) GetPlan() Plan {
	af := a.getFactory()
	if af != nil {
		return af.Plan(af.Metadata[RioOSPlanName])
	}
	return Plan{}
}

func (a *Assembly) GetPlanFactory() *PlanFactory {
	af := a.getFactory()
	if af != nil {
		return af.Spec.Plan
	}
	return &PlanFactory{}
}

func (a *Assembly) Ports() []Port {
	af := a.getFactory()
	if af != nil {
		return af.Ports(af.Metadata[RioOSPlanName])
	}
	return []Port{}
}

func (a *Assembly) Clone(name, reason, message string) *Assembly {
	new := new(Assembly)
	new.Name = name
	new.ObjectMeta = a.ObjectMeta
	new.DeletedAt = ""
	new.TypeMeta = apihelpers.TypeMeta(new)
	new.Status = &AssemblyStatus{}
	return new
}

func (a *Assembly) ContainerV1(image string) *Container {
	container := &Container{
		Name:  strings.Replace(a.Name, ".", "-", -1),
		Image: image,
		TTY:   true,
	}
	if image == "" {
		container.Image = a.ContainerImageName()
	}

	container.ImagePullPolicy = PullIfNotPresent
	cports := []ContainerPort{}
	for _, port := range a.Ports() {
		c := ContainerPort{
			ContainerPort: port.ContainerPort,
			HostPort:      port.HostPort,
			HostIP:        port.HostIP,
			Protocol:      port.Protocol,
		}
		cports = append(cports, c)
	}
	// ports := strings.Split(a.Metadata["rioos_sh_container_ports"], ",")
	// for _, port := range ports {
	// 	hostport, containerport := strings.Split(port, ":")
	// 	hport, _ := strconv.Atoi(hostport)
	// 	cport, _ := strconv.Atoi(containerport)
	//
	// }

	quantityRegex := regexp.MustCompile("[Bb].*")
	mem := strings.Replace(strings.TrimSpace(quantityRegex.ReplaceAllString(a.Memory(), "")), " ", "", -1)
	stg := strings.Replace(strings.TrimSpace(quantityRegex.ReplaceAllString(a.Storage(), "")), " ", "", -1)
	container.Resources.Limits = ResourceList{
		ResourceCPU:     resource.MustParse(a.Cpu()),
		ResourceMemory:  resource.MustParse(mem),
		ResourceStorage: resource.MustParse(stg),
	}

	container.Ports = cports
	return container
}

func resourceUnitValidate(s string) bool {
	quantityRegex := regexp.MustCompile("[Bb].*")
	mem := strings.Replace(strings.TrimSpace(quantityRegex.ReplaceAllString(s, "")), " ", "", -1)
	return unitParse.MatchString(mem)
}

func Device(path string) string {
	switch filepath.Ext(path) {
	case ".iso":
		return "cdrom"
	case ".qcow2", ".qcow":
		return "disk"
	case ".img", ".raw":
		return "disk"
	}
	return ""
}

func DeviceType(path string) string {
	switch filepath.Ext(path) {
	case ".iso":
		return "raw"
	case ".qcow2", ".qcow":
		return "qcow2"
	case ".img", ".raw":
		return "raw"
	}
	return ""
}

func (s *AssemblyStatus) RemoveCondition(asmCond AssemblyConditionType) {
	copyCond := make([]AssemblyCondition, 0)
	for _, c := range s.Conditions {
		if c.ConditionType != asmCond {
			copyCond = append(copyCond, c)
		}
	}
	s.Conditions = copyCond
}

func (s *AssemblyStatus) IsConditionEmpty() bool {
	s.RemoveCondition(AssemblyConditionType(""))
	return len(s.Conditions) <= 0
}

// UpdateAssemblyCondition updates existing assembly condition or creates a new one. Sets LastTransitionTime to now if the
// status has changed.
// Returns true if assembly condition has changed or has been added.
func (status *AssemblyStatus) UpdateAssemblyCondition(condition *AssemblyCondition) bool {
	condition.LastTransitionTime = metav1.Now().String()
	// Try to find this assembly condition.
	conditionIndex, oldCondition := status.GetAssemblyCondition(condition.ConditionType)

	if oldCondition == nil {
		// We are adding new assembly condition.
		status.Conditions = append(status.Conditions, *condition)
		return true
	}
	// We are updating an existing condition, so we need to check if it has changed.
	if condition.Status == oldCondition.Status {
		condition.LastTransitionTime = oldCondition.LastTransitionTime
	}

	isEqual := condition.Status == oldCondition.Status &&
		condition.Reason == oldCondition.Reason &&
		condition.Message == oldCondition.Message &&
		condition.LastProbeTime == oldCondition.LastProbeTime &&
		condition.LastTransitionTime == oldCondition.LastTransitionTime

	status.Conditions[conditionIndex] = *condition
	// Return true if one of the fields have changed.
	return !isEqual
}

func (status *AssemblyStatus) IsConditionTrue(asmCond AssemblyConditionType) (avail bool, ok bool) {
	_, condition := status.GetAssemblyCondition(asmCond)
	if condition != nil {
		return true, condition.Status == ConditionTrue
	}
	return false, false
}

// IsAssemblyReady returns true if a assembly is ready; false otherwise.
func (assembly *Assembly) IsAssemblyReady() bool {
	return assembly.Status.IsAssemblyReadyConditionTrue()
}

var ReadyStateConditions = map[AssemblyConditionType]ConditionStatus{
	AssemblyStorageReady: ConditionTrue,
	NetworkBridgeReady:   ConditionTrue,
	BluePrintReady:       ConditionTrue,
	HypervisorReady:      ConditionTrue,
	ImageNotCloned:       ConditionFalse,
	ImageNotFound:        ConditionFalse,
}

func (assembly *Assembly) IsAssemblyFailed() (bool, []string) {
	var failureReasons []string
	if assembly.Status.Phase != AssemblyFailed {
		return false, failureReasons
	}
	failureReasons = assembly.AssemblyFailureReason()
	if len(failureReasons) == 0 {
		failureReasons = append(failureReasons, assembly.Status.Reason)
	}
	return true, failureReasons
}

func (assembly *Assembly) AssemblyFailureReason() []string {
	var failureReasons []string
	for condition, expectedStatus := range ReadyStateConditions {
		_, condition := assembly.Status.GetAssemblyCondition(condition)
		if condition != nil && condition.Status != expectedStatus {
			failureReasons = append(failureReasons, condition.Reason)
		}
	}
	return failureReasons
}

// IsAssemblyReadyConditionTrue retruns true if a assembly is ready; false otherwise.
func (status *AssemblyStatus) IsAssemblyReadyConditionTrue() bool {
	condition := status.GetAssemblyReadyCondition()
	return condition != nil && condition.Status == ConditionTrue
}

// GetAssemblyReadyCondition extracts the assembly ready condition from the given status and returns that.
// Returns nil if the condition is not present.
func (status *AssemblyStatus) GetAssemblyReadyCondition() *AssemblyCondition {
	_, condition := status.GetAssemblyCondition(AssemblyReady)
	return condition
}

// GetAssemblyCondition extracts the provided condition from the given status and returns that.
// Returns nil and -1 if the condition is not present, and the index of the located condition.
func (status *AssemblyStatus) GetAssemblyCondition(conditionType AssemblyConditionType) (int, *AssemblyCondition) {
	if status == nil {
		return -1, nil
	}
	for i := range status.Conditions {
		if status.Conditions[i].ConditionType == conditionType {
			return i, &status.Conditions[i]
		}
	}
	return -1, nil
}

func (af *AssemblyFactory) ParentId() string {
	_, uid := apihelpers.GetOwnerReference(af, "StacksFactory")
	return uid
}

func (af *AssemblyFactory) ContainerImageName() string {
	if result := af.Resources[CONTAINER_IMAGE]; result != "" {
		return result
	}

	return af.containerImageName()
}

func (af *AssemblyFactory) CpuShares() int {
	cpuu := af.CPU()
	if cpu, err := strconv.Atoi(cpuu); err == nil {
		return cpu
	}
	return 0
}

func (af *AssemblyFactory) Storage() string {
	return af.Resources["storage"]
}

func (af *AssemblyFactory) Memory() string {
	return af.Resources["memory"]
}

func (af *AssemblyFactory) CPU() string {
	return af.Resources["cpu"]
}

func (af *AssemblyFactory) provisionName() string {
	if af.Spec.Plan != nil {
		planCategory := af.Spec.Plan.GetCategory(af.Metadata[RioOSPlanName])
		return string(planCategory)
	}
	return ""
}

func (af *AssemblyFactory) diskDriver() string {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.diskDriver(af.Metadata[RioOSPlanName])
	}
	return ""
}

func (af *AssemblyFactory) IsContainer() bool {
	if af.Spec.Plan != nil && af.Spec != nil {
		return af.Spec.Plan.isContainer(af.Metadata[RioOSPlanName])
	}
	return false
}

func (af *AssemblyFactory) IsMachine() bool {
	if af.Spec.Plan != nil && af.Spec != nil {
		return af.Spec.Plan.isMachine(af.Metadata[RioOSPlanName])
	}
	return false
}

func (af *AssemblyFactory) isBlockChain() bool {
	if af.Spec.Plan != nil && af.Spec != nil {
		return af.Spec.Plan.isBlockChain(af.Metadata[RioOSPlanName])
	}
	return false
}

func (af *AssemblyFactory) isTemplate() bool {
	if af.Spec.Plan != nil && af.Spec != nil {
		return af.Spec.Plan.isTemplate(af.Metadata[RioOSPlanName])
	}
	return false
}

func (af *AssemblyFactory) ImageName() (result string) {
	if af.Spec.Plan != nil && af.Spec != nil {
		return af.Spec.Plan.ImageName(af.Metadata[RioOSPlanName])
	}
	return
}

func (af *AssemblyFactory) ImageNameWithExtension() (result string) {
	if af.Spec.Plan != nil && af.Spec != nil {
		return af.Spec.Plan.ImageNameWithExtension(af.Metadata[RioOSPlanName])
	}
	return
}

func (af *AssemblyFactory) containerImageName() (result string) {
	if af.Spec.Plan != nil && af.Spec != nil {
		return af.Spec.Plan.ImageName(af.Metadata[RioOSPlanName])
	}
	return
}

func (af *AssemblyFactory) Version(name string) string {
	var vers string
	if af.Spec.Plan != nil && af.Spec != nil {
		plan := af.Spec.Plan.getPlan(name)
		if plan.Name == name {
			vers = plan.version()
		}
	}
	return vers
}

func (af *AssemblyFactory) Ports(name string) []Port {
	if af.Spec.Plan != nil && af.Spec != nil {
		plan := af.Spec.Plan.getPlan(name)
		if plan.Name == name {
			return plan.Ports
		}
	}
	return []Port{}
}

func (af *AssemblyFactory) Plan(name string) Plan {
	if af.Spec.Plan != nil && af.Spec != nil {
		plan := af.Spec.Plan.getPlan(name)
		if plan.Name == name {
			return plan
		}
	}
	return Plan{}
}

func (s *AssemblyFactoryStatus) GetCondition(afType AssemblyFactoryConditionType) *AssemblyFactoryCondition {
	if s.Conditions == nil {
		s.Conditions = []AssemblyFactoryCondition{}
	}
	for _, cond := range s.Conditions {
		if cond.Type == afType {
			return &cond
		}
	}
	return nil
}

func (s *AssemblyFactoryStatus) SetCondition(afType AssemblyFactoryConditionType, status ConditionStatus, reason, message string) {
	if s.Conditions == nil {
		s.Conditions = make([]AssemblyFactoryCondition, 0)
	}
	s.RemoveCondition(afType)
	s.Conditions = append(s.Conditions, AssemblyFactoryCondition{
		Type:               afType,
		Status:             status,
		Reason:             reason,
		Message:            message,
		LastTransitionTime: time.Now().String(),
		LastUpdateTime:     time.Now().String(),
	})
}

func (s *AssemblyFactoryStatus) RemoveCondition(afType AssemblyFactoryConditionType) {
	newConds := make([]AssemblyFactoryCondition, 0)
	if s.Conditions == nil {
		s.Conditions = newConds
		return
	}
	for _, cond := range s.Conditions {
		if cond.Type != afType {
			newConds = append(newConds, cond)
		}
	}
	s.Conditions = newConds
}

func (i InstanceType) String() string {
	return string(i)
}

func (i InstanceType) Provisioner() string {
	strs := strings.Split(string(i), "::")
	if len(strs) > 1 {
		prs := strings.Split(strs[0], ":")
		if len(prs) > 2 {
			return prs[2]
		}
	}
	return ""
}

func (i InstanceType) Instance() string {
	strs := strings.Split(string(i), "::")
	if len(strs) > 1 {
		return strs[1]
	}
	return ""
}

func (a *Assembly) NewAssemblyJob(action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta:   apihelpers.TypeMeta(jobv1.Job{}),
		ObjectMeta: apihelpers.FormObjectMeta(a, a.Id, apihelpers.ConcatRandonString(a.Name, 8)),
		Spec: &jobv1.Spec{
			Group:  jobv1.AssemblyJob,
			Action: action,
			NodeID: a.GetNodeID(),
		},
		Status: &jobv1.JobStatus{
			Phase:   jobv1.JobPending,
			Message: fmt.Sprintf("New assembly job is initialzing for (%s)", a.Name),
			Conditions: []jobv1.JobCondition{
				{
					Type:   "",
					Status: "",
				},
			},
		},
	}
}

func (v *Volume) OwnerId(kind string) string {
	for _, owner := range v.GetOwnerReferences() {
		if kind == owner.Kind {
			return owner.UID
		}
	}
	return ""
}

func (a *Assembly) ValidateAssemblyBluePrint() (ok bool, reason string) {
	// Validating image name
	if len(a.GetImageName()) <= 0 {
		reason = "Image name empty"
		return
	}
	if a.Storage() == emptySize || a.Cpu() == "0" || a.Memory() == emptySize {
		reason = fmt.Sprintf("Resource value is empty {cpu: %s, memory: %s ,storage: %s} : Must have atleast minimum quantity value {cpu: 1, memory: 1 GiB,storage: 2 GiB}", a.Cpu(), a.Memory(), a.Storage())
		return
	}
	// validation system unit size (GiB, MiB..)
	if !resourceUnitValidate(a.Memory()) || !resourceUnitValidate(a.Storage()) {
		reason = fmt.Sprintf("Wrong format of size memory(%s) or stroage (%s) : quantities must match the regular expression [Gib/gib, Mib/mib, Tib/tib]", a.Memory(), a.Storage())
		return
	}

	if len(a.provisionName()) <= 0 {
		reason = "Plan category empty"
		return
	}

	ok = true
	return
}
