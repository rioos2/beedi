/*Copyright (c) 2018 Rio Advancement Inc.*/

package scheduler

type SchedulerManager interface {
	Run(*Scheduler)
	schedule()
	assume(interface{}, string) error
}
