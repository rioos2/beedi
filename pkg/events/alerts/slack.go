package alerts

import (
	// "github.com/Bowery/slack"
	"os"
	"strings"
	"io/ioutil"
	"fmt"
	"path/filepath"
	"github.com/nlopes/slack"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
)

type slacker struct {
	token string
	chnl  string
}

const (
	defaultTempPath =  "/var/lib/rioos/tmp/"
)

func NewSlack(m map[string]string) Notifier {
	 _ = os.MkdirAll(defaultTempPath, 0750)
	return &slacker{token: m[constants.TOKEN], chnl: m[constants.USERNAME]}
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
	return s.message(edata)
}

func (s *slacker) message(edata EventData) error {
	params := slack.PostMessageParameters{}
	api := slack.New(s.token)
	message := edata.M["message"]
	_, timestamp, err := api.PostMessage(s.chnl, message, params)
	if err != nil {
		fmt.Printf("error send message %s  : %s\n",message, err)
		return err
	}
	fmt.Printf("\nMessage successfully sent to channel %s at %s\n", s.chnl, timestamp)
  return nil
}

func (s *slacker) fileupload(edata EventData) error {
	name := edata.M["filename"]
	extn := edata.M["file_type"]
	message := edata.M["file_description"]
	title := edata.M["file_title"]

	api := slack.New(s.token)
	fileName := fmt.Sprintf("%s.%s",name, strings.ToLower(extn))
	tempFile := filepath.Join(defaultTempPath,fileName)
  err := ioutil.WriteFile(tempFile, edata.B, 0644)
  if err != nil {
    fmt.Printf("err write file %v", err)
		return err
  }

  r, err := os.Open(tempFile)
  if err != nil {
    fmt.Printf("err read file %v", err)
		return err
  }
  fileparam := slack.FileUploadParameters{
    Reader:         r,
    Filename:       fileName,
    Title:          title,
    InitialComment: message,
    Channels:       []string{s.chnl},
  }

  _, err = api.UploadFile(fileparam)
  if err != nil {
    fmt.Printf("\n write png err %v", err)
		return err
  }
  fmt.Printf("\nFile uploaded successfully sent to channel %s at %s\n", s.chnl)
	return nil
}
