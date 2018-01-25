package alerts

import (
	"fmt"
	"github.com/golang/glog"
	"github.com/nlopes/slack"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	// "time"
	"math/rand"
)

type slacker struct {
	token  string
	chnl   string
	client *slack.Client
}

const (
	defaultTempPath = "/var/lib/rioos/tmp/"
)

func NewSlack(m map[string]string) Notifier {
	_ = os.MkdirAll(defaultTempPath, 0750)
	glog.V(4).Infof("[SLACK] token: %s  username: %s", m[constants.TOKEN], m[constants.USERNAME])
	return &slacker{token: m[constants.TOKEN], chnl: m[constants.USERNAME], client: slack.New(m[constants.TOKEN])}
}

func (s *slacker) satisfied(eva EventAction) bool {
	if eva == STATUS {
		return false
	}
	return true
}

func (s *slacker) Notify(eva EventAction, edata EventData) error {
	if !s.satisfied(eva) {
		return nil
	}

	if len(edata.B) > 0 {
		return s.fileupload(edata)
	}
	return s.message(eva, edata)
}

func (s *slacker) channelID(chanName string) (string, error) {
	var chanID string
	groups, err := s.client.GetGroups(false)
	if err != nil {
		fmt.Printf("%s\n", err)
		return chanID, err
	} else {
		for _, group := range groups {
			if group.ID == chanName || group.Name == chanName {
				chanID = group.ID
				break
			}
		}
	}

	if len(chanID) <= 0 {
		glog.V(4).Infof("\n no group available with %s name/id  \n", chanName)
		channels, err := s.client.GetChannels(true)
		if err != nil {
			glog.V(4).Infof("%s\n", err)
			return chanID, err
		}
		for _, channel := range channels {
			if channel.ID == chanName || channel.Name == chanName {
				chanID = channel.ID
				break
			}
		}
	}

	if len(chanID) <= 0 {
		fmt.Printf("\n no group/Channel available with %s name/id  \n", chanName)
		return chanID, err
	}
	return chanID, nil
}

func (s *slacker) message(eva EventAction, edata EventData) error {
	params := slack.PostMessageParameters{}
	message := edata.M["message"]
	if message == "" {
		message = subject(eva)
	}
	_, timestamp, err := s.client.PostMessage(s.chnl, message, params)
	if err != nil {
		glog.V(4).Infof("error send message %s  : %s\n", message, err)
		return err
	}
	glog.V(4).Infof("\nMessage successfully sent to channel %s at %s\n", s.chnl, timestamp)
	return nil
}

func writeFile(data []byte, fileName string) (string, error) {
	tempFile := filepath.Join(defaultTempPath, fileName)
	err := ioutil.WriteFile(tempFile, data, 0644)
	if err != nil {
		glog.V(4).Infof("err write file %v", err)
		return tempFile, err
	}
	return tempFile, err
}

func remove(file string) error {
	return os.Remove(file)
}

func fileNameWithUnique(edata EventData) string {
	// suffix := time.Now().Format(time.RFC3339Nano)
	suffix := rand.Intn(1000)
	name := edata.M[constants.FILE_NAME]
	extn := edata.M[constants.FILE_TYPE]
	return fmt.Sprintf("%s_%d.%s", suffix, name, strings.ToLower(extn))
}

func fileName(edata EventData) string {
	name := edata.M[constants.FILE_NAME]
	extn := edata.M[constants.FILE_TYPE]
	return fmt.Sprintf("%s.%s", name, strings.ToLower(extn))
}

func (s *slacker) fileupload(edata EventData) error {
	filename := fileName(edata)
	if filename == "" {
		return fmt.Errorf("empty name of file and extention")
	}
	message := edata.M[constants.FILE_DESCRIPTION]
	title := edata.M[constants.FILE_TITLE]
	filepath, err := writeFile(edata.B, filename)
	if err != nil {
		glog.V(4).Infof("err write file %v", err)
		return err
	}

	r, err := os.Open(filepath)
	if err != nil {
		glog.V(4).Infof("err read file %v", err)
		return err
	}

	defer r.Close()
	defer remove(filepath)

	fileparam := slack.FileUploadParameters{
		Reader:         r,
		Filename:       filename,
		Title:          title,
		InitialComment: message,
		Channels:       []string{s.chnl},
	}

	_, err = s.client.UploadFile(fileparam)
	if err != nil {
		glog.V(4).Infof("\n write png err %v", err)
		return err
	}
	glog.V(4).Infof("\nFile uploaded successfully sent to channel %s at %s\n", s.chnl)
	return nil
}
