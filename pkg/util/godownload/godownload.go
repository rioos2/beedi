package godownload

import (
	"archive/zip"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	log "github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gopkg.in/yaml.v2"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//GoDownload provides main struct for global config and downloading items
type GoDownload struct {

	//Overwrite provides overwriting file with same name
	Overwrite bool

	//Always create new file. If file with same name exist
	// create "file_1"
	Alwaysnew bool

	//UserAgent provides setting user agent for http request
	UserAgent string

	//Retry provides number of attempts to download file
	Retry int

	//Authentication before downloading. Auth in the format username:password
	Auth string

	//Specify archive format for downloaded file
	Archive string

	//Path to the config file
	Configpath string

	//Directory for downloaded file
	Outdir string
}

type Options struct {

	// Url parameter needs only for DownloadMany.
	// In the case with Download. This paremeter will be ignore
	Url string

	//Download web page instead file
	Page bool

	//Outpath sets the path of the downloaded file
	Outpath string

	//Overwrite provides overwriting file with same name
	Overwrite bool

	//Always create new file. If file with same name exist
	// create "file_1"
	Alwaysnew bool

	//UserAgent provides setting user agent for http request
	UserAgent string

	//Retry provides number of attempts to download file
	Retry int

	//Authentication before downloading. Auth in the format username:password
	Auth string

	//Specify archive format for downloaded file
	Archive string

	Transport http.RoundTripper

	//TODO
	TimeLimit time.Time
}

//Downloading provides file downloading
func (gd *GoDownload) Download(path string, opt *Options) error {
	if gd.Configpath != "" {
		opta, err := loadConfig(gd.Configpath)
		if err != nil {
			log.Errorf("%v", err)
			return err
		}
		gd = opta
	}

	if opt == nil {
		opt = &Options{
			Overwrite: gd.Overwrite,
			Alwaysnew: gd.Alwaysnew,
			UserAgent: gd.UserAgent,
			Retry:     gd.Retry,
			Auth:      gd.Auth,
			Archive:   gd.Archive,
		}
	}

	if opt.Page {
		result, err := gd.pageDownload(path, opt)
		if err != nil {
			log.Errorf("%v", err)
			return err
		}

		createTargetFile(opt.Outpath)

		starttime := time.Now()
		errwrite := ioutil.WriteFile(opt.Outpath, []byte(result), 0777)
		if errwrite != nil {
			log.Errorf("%v", errwrite)
			return errwrite
		}
		log.Infof(fmt.Sprintf("Finish to download from %s in %s.", path,
			time.Since(starttime)))

	} else {
		if err := gd.fileDownload(path, opt); err != nil {
			log.Errorf("%v", err)
			return err
		}
	}
	return nil
}

//DownloadMany provides downloading several files
func (gd *GoDownload) DownloadMany(items []*Options) error {
	runtime.GOMAXPROCS(runtime.NumCPU())
	var wg sync.WaitGroup
	var err error
	for _, item := range items {
		wg.Add(1)
		go func(it *Options) {
			if err = gd.Download(it.Url, it); err != nil {
				log.Errorf("%v", err)
				return
			}
			wg.Done()
		}(item)
	}
	wg.Wait()
	return err
}

//DownloadManySimple is identical for DownloadMany, but as arguments is slice of url
func (gd *GoDownload) DownloadManySimple(items []string) error {
	result := []*Options{}
	var errs []error
	for _, item := range items {
		if outupt, err := getFileNameFromUrl(item); err != nil {
			errs = append(errs, err)
			log.Errorf("Error get file name from url err :%v", err)
		} else {
			result = append(result, &Options{Url: item, Outpath: outupt})
		}
	}
	if err := gd.DownloadMany(result); err != nil {
		errs = append(errs, err)
		log.Errorf("DownloadMany err :%v", err)
	}
	if len(errs) > 0 {
		return fmt.Errorf("%v", errs)
	}
	return nil

}

//FromFile provides getting links from file and download
func (gd *GoDownload) FromFile(path string) {
	urls := fromFile(path)
	gd.DownloadManySimple(urls)
}

//fileDownload method provides downloading files
func (gd *GoDownload) fileDownload(path string, opt *Options) error {
	if gd.Outdir != "" {
		if err := createDir(gd.Outdir); err != nil {
			return err
		}
		if opt.Outpath != "" {
			opt.Outpath = fmt.Sprintf("%s/%s", gd.Outdir, opt.Outpath)
		} else {
			opt.Outpath = gd.Outdir
		}
	}

	outpath, err := outpathResolver(path, opt)
	if err != nil {
		return err
	}

	//Last chance to check if outpath is not empty
	if outpath == "" {
		log.Warningf("Something went wrong and outpath is empty")
		return fmt.Errorf("Something went wrong and outpath is empty")
	}

	createTargetFile(outpath)
	retry := 0
	useragent := ""
	auth := ""
	if opt != nil {
		retry = opt.Retry
		useragent = opt.UserAgent
		auth = opt.Auth
	}
	log.Infof(fmt.Sprintf("Start to download from %s", path))
	starttime := time.Now()
	resp, err := downloadGeneral(retry, path, useragent, auth, opt)
	if err != nil {
		log.Errorf("Download failed err: %v", err)
		return err
	}
	defer resp.Body.Close()
	transfered, err := copyToFile(resp.Body, outpath)
	if err != nil {
		return err
	}
	log.Infof(fmt.Sprintf("Finish to download from %s in %s. Transfered bytes: %d", path,
		time.Since(starttime), transfered))
	if opt != nil && opt.Archive == "zip" {
		err := zipPack(outpath)
		if err != nil {
			log.Errorf("Error to create zeip archive err: %v", err)
			return err
		}
		os.Remove(outpath)
	}
	return nil
}

func (gd *GoDownload) pageDownload(path string, opt *Options) (string, error) {
	if opt.Outpath != "" {
		return "", errors.New("Outpath not specified")
	}

	response, err := http.Get(path)
	if err != nil {
		return "", err
	}

	defer response.Body.Close()
	contents, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return "", err
	}

	return string(contents), nil
}

func checkExist(path string) bool {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false
	}

	return true
}

func createTargetFile(path string) {
	res, err := os.Create(path)
	if err != nil {
		panic(err)
	}

	defer res.Close()
}

//Main inner method for downloading
func download(url, useragent, auth string, opts *Options) (*http.Response, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	if opts.Transport != http.DefaultTransport {
		client = &http.Client{Transport: opts.Transport}
	} else {
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		client = &http.Client{Transport: tr}
	}

	if auth != "" {
		res := strings.Split(auth, ":")
		if len(res) != 2 {
			return nil, errors.New("Authentication must be in the format username:password")
		}
		req.SetBasicAuth(res[0], res[1])
	}

	if useragent != "" {
		req.Header.Set("User-Agent", useragent)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if err := IsErrorResponse(resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func IsErrorResponse(resp *http.Response) error {
	if resp.StatusCode != 200 || resp.StatusCode != 202 {
		eres := &apihelpers.Error{}
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Errorf("Http response body parse error : %v", err.Error())
		}
		if err := json.Unmarshal(body, eres); err != nil {
			log.Errorf("Json Parse error : %v", err.Error())
			return fmt.Errorf("%v", string(body))
		}
		return fmt.Errorf("Download failed because (%s) err: %s", eres.Reason, eres.Message)
	}
	return nil
}

//Set timer for checking
func timer(num int) {
	timer1 := time.NewTimer(time.Duration(num) * time.Second)
	expired := make(chan bool)
	go func() {
		<-timer1.C
		expired <- true
	}()
}

func downloadGeneral(retry int, url, useragent, auth string, opts *Options) (*http.Response, error) {
	retrynums := 0
	for {
		res, err := download(url, useragent, auth, opts)
		if err == nil {
			return res, nil
		} else if retry == 0 {
			return nil, err
		} else {
			if retrynums == retry {
				return nil, err
			}
		}
		log.Infof(fmt.Sprintf("Tried again to download from %s", url))
		retrynums += 1
		time.Sleep(100 * time.Millisecond)
	}
}

//copy to file
func copyToFile(resp io.Reader, outpath string) (int, error) {
	dst := &bytes.Buffer{}

	_, err := io.Copy(dst, resp)
	if err != nil {
		log.Errorf("%v", err)
		return 0, err
	}

	errwrite := ioutil.WriteFile(outpath, dst.Bytes(), 0777)
	if errwrite != nil {
		log.Errorf("%v", errwrite)
		return 0, errwrite
	}
	return dst.Len(), nil
}

func getFileNameFromUrl(urlitem string) (string, error) {
	res, err := url.Parse(urlitem)
	if err != nil {
		log.Errorf("%v", err)
		return "", err
	}

	items := strings.Split(res.Path, "/")
	return items[len(items)-1], nil
}

//outpathResolver provides correct outpath for downloaded file
//It's done for better view of the Download method
func outpathResolver(path string, item *Options) (outpath string, err error) {
	if item != nil {
		//Default value for outpath
		outpath = item.Outpath

		//Check if outpath is exist
		if checkExist(item.Outpath) {
			//Also, if we create new file, anyway
			if item.Alwaysnew {
				ext := filepath.Ext(outpath)

				//In this case, outpath is directory
				if ext == "" {
					if name, err := getFileNameFromUrl(path); err == nil {
						outpath = outpath + "/" + name
					}
				}
				//dupcount always returns non-zero value
				dupcount := fileCount(outpath)
				newname := outpath[0:len(outpath)-len(ext)] +
					fmt.Sprintf("_%d", dupcount+1)
				if len(ext) > 0 {
					newname = newname + ext
				}
				if filepath.Dir(outpath) == "." {
					outpath = filepath.Dir(outpath) + "/" + newname
				} else {
					outpath = newname
				}
				//outpath = filepath.Dir(outpath) + "/" + newname
			} else if !item.Overwrite {
				err = fmt.Errorf("File %s already exist. You can set Options.Overwrite = true for overwrite this file", path)
				log.Errorf("%v", err)
				return outpath, err
			}
		} else {
			if item.Outpath != "" {
				return outpath, nil
			}

			if path, err := getFileNameFromUrl(path); err == nil {
				outpath = path
			}

			if item.Overwrite {
				return outpath, nil
			}

			if checkExist(outpath) {
				err = fmt.Errorf("File %s already exist. You can set Options.Overwrite = true for overwrite this file", path)
				log.Errorf("%v", err)
				return outpath, err
			}
		}
	} else {
		outpath, err = getFileNameFromUrl(path)
		if err != nil {
			return outpath, err
		}
		if checkExist(outpath) {
			err = fmt.Errorf("File %s already exist. You can set Options.Overwrite = true for overwrite this file", path)
			log.Errorf("%v", err)
			return outpath, err
		}
	}

	return outpath, nil
}

//Pack output files to zip archive
func zipPack(path string) error {
	newfile, err := os.Create(path + ".zip")
	if err != nil {
		return err
	}
	defer newfile.Close()
	zipit := zip.NewWriter(newfile)
	defer zipit.Close()
	zipfile, err := os.Open(path)
	if err != nil {
		return err
	}
	defer zipfile.Close()
	info, err := zipfile.Stat()
	if err != nil {
		return err
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Method = zip.Deflate

	writer, err := zipit.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(writer, zipfile)
	log.Infof(fmt.Sprintf("Output as %s", path+".zip"))
	return err
}

//load config data from .yaml path
func loadConfig(path string) (*GoDownload, error) {
	var opt GoDownload
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	errconf := yaml.Unmarshal([]byte(data), &opt)
	if errconf != nil {
		return nil, errconf
	}
	return &opt, nil
}

//create dir for downloading
func createDir(dirname string) error {
	if _, err := os.Stat(dirname); os.IsNotExist(err) {
		errmk := os.Mkdir(dirname, 0777)
		if errmk != nil {
			log.Errorf("%v", errmk)
			return errmk
		}
	}
	return nil
}
