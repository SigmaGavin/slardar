package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli"
	"gitlab.hobot.cc/aidi/slardar/log"
	"gitlab.hobot.cc/aidi/slardar/tools/gentpl"
	"gitlab.hobot.cc/aidi/slardar/tools/protobuilder"
	"gitlab.hobot.cc/aidi/slardar/tools/utils"
)

const Version = "v0.1.5"

func checkOs() error {
	sysType := runtime.GOOS
	if sysType == "darwin" || sysType == "linux" {
		return nil
	}
	return errors.New("AIDI-Gin Current version: " + Version + " not support windows OS now")
}

func checkCommand(cmdstr string) error {
	cmd := exec.Command("which", cmdstr)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command [%s] not found: %s", cmdstr, err)
	}
	return nil
}

func checkPrerequisite(c *cli.Context) error {
	err := checkCommand("protoc")
	if err != nil {
		return errors.New("protoc not installed: " + "安装 protoc  https://grpc.io/docs/protoc-installation/")
	}
	cmdOut, err := RunCommand("go", "env", "-json")
	if err != nil {
		return err
	}
	goEnvMap := map[string]string{}
	err = json.Unmarshal([]byte(cmdOut), &goEnvMap)
	if err != nil {
		return err
	}
	gopath := goEnvMap["GOPATH"]

	path := os.Getenv("PATH")
	if !strings.Contains(path, gopath+"/bin") {
		newPath := gopath + "/bin:" + path
		err = os.Setenv("PATH", newPath)
		if err != nil {
			return err
		}
	}

	err = checkCommand("protoc-gen-go")
	if err != nil {
		_, err = RunCommand("go", "install", "google.golang.org/protobuf/cmd/protoc-gen-go@latest")
		if err != nil {
			return err
		}
	}
	err = checkCommand("protoc-gen-gin")
	if err != nil {
		_, err = RunCommand("go", "install", "github.com/x-lambda/protoc-gen-gin@latest")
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

func checkProjectPwd(c *cli.Context) (err error) {
	pwd, _ := os.Getwd()
	contentList, err := ioutil.ReadDir(pwd)
	void := struct{}{}
	mustDirs := map[string]struct{}{"api": void, "model": void, "service": void}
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

func NewService(c *cli.Context) error {
	SetLogLevel(c)
	err := checkOs()
	if err != nil {
		return err
	}

	projectName := c.String("name")
	conf := &gentpl.Config{ProjectName: projectName}
	return gentpl.NewGen(conf).ProjectSkeleton()
}

func GenProtoc(c *cli.Context) error {
	SetLogLevel(c)
	err := checkOs()
	if err != nil {
		return err
	}
	err = checkProjectPwd(c)
	if err != nil {
		return err
	}
	err = checkPrerequisite(c)
	if err != nil {
		return err
	}
	return protobuilder.NewProtobuilder().Build()

}

func NewModule(c *cli.Context) error {
	SetLogLevel(c)
	err := checkOs()
	if err != nil {
		return err
	}
	moduleName := c.String("name")
	err = checkProjectPwd(c)
	if err != nil {
		return err
	}
	conf := &gentpl.Config{}
	return gentpl.NewGen(conf).NewModule(moduleName)
}

var commands = []cli.Command{
	{
		Name:   "new",
		Usage:  "Create a new project service skeleton",
		Action: NewService,
		Flags: []cli.Flag{
			cli.StringFlag{
				Name:     "name, n",
				Required: true,
				Usage:    "`ProjectName` of the service",
			},
			cli.BoolFlag{
				Name:  "dlog, l",
				Usage: "Display the debug log",
			},
		},
	},
	{
		Name:   "module",
		Usage:  "Create a module for the project",
		Action: NewModule,
		Flags: []cli.Flag{
			cli.StringFlag{
				Name:     "name, n",
				Required: true,
				Usage:    "`ModuleName` of the module",
			},
			cli.BoolFlag{
				Name:  "dlog, l",
				Usage: "Display the debug log",
			},
		},
	},
	{
		Name:   "proto",
		Usage:  "Generate protoc-gen-go and protoc-gen-gin",
		Action: GenProtoc,
		Flags: []cli.Flag{
			cli.BoolFlag{
				Name:  "dlog, l",
				Usage: "Display the debug log",
			},
		},
	},
}

func SetLogLevel(c *cli.Context) {
	isDebugLevel := c.Bool("dlog")
	if isDebugLevel {
		log.SetLevel(logrus.DebugLevel)
	}
}

func main() {
	run()
}

func run() {
	app := cli.NewApp()
	app.Version = Version
	app.Usage = "a cli tool to generate server framework based Gin with proto"
	app.Commands = commands
	if err := app.Run(os.Args); err != nil {
		utils.ErrorExit(err)
	}
}
