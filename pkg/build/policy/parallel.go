/* Copyright (c) 2018 Rio Advancement Inc. */

package policy

import (
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	buildutil "gitlab.com/rioos/beedi/pkg/build/util"
	buildclient "gitlab.com/rioos/beedi/pkg/client/clientset"
	buildlister "gitlab.com/rioos/beedi/pkg/client/listers/build/v1"
)

// ParallelPolicy implements the RunPolicy interface. Build created using this
// run policy will always run as soon as they are created.
// This run policy does not guarantee that the builds will complete in same
// order as they were created and using this policy might cause unpredictable
// behavior.
type ParallelPolicy struct {
	BuildLister  buildlister.BuildLister
	BuildUpdater buildclient.Interface
}

// IsRunnable implements the RunPolicy interface. The parallel builds are run as soon
// as they are created. There is no build queue as all build run asynchronously.
func (s *ParallelPolicy) IsRunnable(build *buildapi.Build) (bool, error) {
	bcName := buildutil.ConfigNameForBuild(build)
	if len(bcName) == 0 {
		return true, nil
	}
	return !hasRunningSerialBuild(s.BuildLister, build.Namespace, bcName), nil
}

// Handles returns true for the build run parallel policy
func (s *ParallelPolicy) Handles(policy buildapi.BuildRunPolicy) bool {
	return policy == buildapi.BuildRunPolicyParallel
}
