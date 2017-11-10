/*
Copyright 2014 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Reads the job configuration from an HTTP GET response.
package config

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	// "gitlab.com/rioos/beedi/pkg/api"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

type sourceURL struct {
	url         string
	header      http.Header
	nodeName    types.NodeName
	updates     chan<- interface{}
	data        []byte
	failureLogs int
	client      *http.Client
}

func NewSourceURL(url string, header http.Header, nodeName types.NodeName, period time.Duration, updates chan<- interface{}) {
	config := &sourceURL{
		url:      url,
		header:   header,
		nodeName: nodeName,
		updates:  updates,
		data:     nil,
		// Timing out requests leads to retries. This client is only used to
		// read the manifest URL passed to nodelet.
		client: &http.Client{Timeout: 10 * time.Second},
	}
	glog.V(1).Infof("Watching URL %s", url)
	go wait.Until(config.run, period, wait.NeverStop)
}

func (s *sourceURL) run() {
	if err := s.extractFromURL(); err != nil {
		// Don't log this multiple times per minute. The first few entries should be
		// enough to get the point across.
		if s.failureLogs < 3 {
			glog.Warningf("Failed to read jobs from URL: %v", err)
		} else if s.failureLogs == 3 {
			glog.Warningf("Failed to read jobs from URL. Dropping verbosity of this message to V(4): %v", err)
		} else {
			glog.V(4).Infof("Failed to read jobs from URL: %v", err)
		}
		s.failureLogs++
	} else {
		if s.failureLogs > 0 {
			glog.Info("Successfully read jobs from URL.")
			s.failureLogs = 0
		}
	}
}

func (s *sourceURL) applyDefaults(job *v1.Job) error {
	return applyDefaults(job, s.url, false, s.nodeName)
}

func (s *sourceURL) extractFromURL() error {
	req, err := http.NewRequest("GET", s.url, nil)
	if err != nil {
		return err
	}
	req.Header = s.header
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%v: %v", s.url, resp.Status)
	}
	if len(data) == 0 {
		// Emit an update with an empty JobList to allow HTTPSource to be marked as seen
		s.updates <- riotypes.JobUpdate{Jobs: []*v1.Job{}, Op: v1.UnknownJobs, Source: riotypes.HTTPSource}
		return fmt.Errorf("zero-length data received from %v", s.url)
	}
	// Short circuit if the data has not changed since the last time it was read.
	if bytes.Compare(data, s.data) == 0 {
		return nil
	}
	s.data = data

	// // First try as it is a single job.
	// parsed, job, singleJobErr := tryDecodeSingleJob(data, s.applyDefaults)
	// if parsed {
	// 	if singleJobErr != nil {
	// 		// It parsed but could not be used.
	// 		return singleJobErr
	// 	}
	// 	s.updates <- riotypes.JobUpdate{Jobs: []*v1.Job{job}, Op: v1.UnknownJobs, Source: riotypes.HTTPSource}
	// 	return nil
	// }

	// // That didn't work, so try a list of jobs.
	// parsed, jobList, multiJobErr := tryDecodeJobList(data, s.applyDefaults)
	// if parsed {
	// 	if multiJobErr != nil {
	// 		// It parsed but could not be used.
	// 		return multiJobErr
	// 	}
	// 	jobs := make([]*v1.Job, 0)
	// 	for i := range jobList.Items {
	// 		jobs = append(jobs, &jobList.Items[i])
	// 	}
	// 	s.updates <- riotypes.JobUpdate{Jobs: jobs, Op: v1.UnknownJobs, Source: riotypes.HTTPSource}
	// 	return nil
	// }

	return fmt.Errorf("%v: received '%v', but couldn't parse as "+
		"single (%v) or multiple jobs (%v).\n",
		s.url, string(data))
}
