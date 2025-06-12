package base

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
	"golang.org/x/mod/modfile"
)

func ServiceName(name string) string {
	return export(strings.Split(name, ".")[0])
}
func ServiceNameLower(name string) string {
	return strings.ToLower(strings.Split(name, ".")[0])
}

func export(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

func modName() string {
	modBytes, err := os.ReadFile("go.mod")
	if err != nil {
		if modBytes, err = os.ReadFile("../go.mod"); err != nil {
			return ""
		}
	}
	return modfile.ModulePath(modBytes)
}

func GoPackage(path string) string {
	s := strings.Split(path, "/")
	return modName() + "/" + path + ";" + s[len(s)-1]
}

func ErrorExit(err error) {
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}
}

func CheckOs() error {
	sysType := runtime.GOOS
	if sysType == "darwin" || sysType == "linux" {
		return nil
	}
	return errors.New("AIDI-Gin Current version: " + internal.Version + " not support windows OS now")
}

func CheckCommand(name ...string) error {
	for _, n := range name {
		if _, err := exec.LookPath(n); err != nil {
			return err
		}
	}
	return nil
}

func CheckPrerequisite(c *cli.Context) error {
	err := CheckCommand("protoc")
	if err != nil {
		return errors.New("protoc not installed: " + "安装 protoc  https://grpc.io/docs/protoc-installation/")
	}
	gopath, err := RunCommand("go", "env", "GOPATH")
	if err != nil {
		return err
	}
	path := os.Getenv("PATH")
	if !strings.Contains(path, gopath+"/bin") {
		newPath := gopath + "/bin:" + path
		err = os.Setenv("PATH", newPath)
		if err != nil {
			return err
		}
	}
	return nil
}

func RunCommand(cmdStr string, args ...string) (string, error) {
	cmd := exec.Command(cmdStr, args...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	log.Debugf("Run cmd: %v", cmd)

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("execute [%v] error: %s", cmd, stderr.String())
	}
	outStr, _ := stdout.String(), stderr.String()
	return outStr, nil
}

func CheckProjectPwd(c *cli.Context) (err error) {
	pwd, _ := os.Getwd()
	contentList, err := ioutil.ReadDir(pwd)
	void := struct{}{}
	mustDirs := map[string]struct{}{"api": void, "service": void}
	mustFile := map[string]struct{}{"go.mod": void}
	for _, item := range contentList {
		if _, ok := mustDirs[item.Name()]; item.IsDir() && ok {
			delete(mustDirs, item.Name())
		}
		if _, ok := mustFile[item.Name()]; !item.IsDir() && ok {
			delete(mustFile, item.Name())
		}
	}
	if len(mustDirs) > 0 || len(mustFile) > 0 {
		return errors.New("current dir is not the project root directory")
	}
	return
}

func SetLogLevel(c *cli.Context) {
	isDebugLevel := c.Bool("dlog")
	if isDebugLevel {
		log.SetLevel(logrus.DebugLevel)
	}
}

func GoInstall(path ...string) error {
	for _, p := range path {
		if !strings.Contains(p, "@") {
			p += "@latest"
		}
		log.Infof("go install %s", p)
		cmd := exec.Command("go", "install", p)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}

func MkdirIfNotExist(dir string) error {
	if len(dir) == 0 {
		return nil
	}

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return os.MkdirAll(dir, os.ModePerm)
	}

	return nil
}
