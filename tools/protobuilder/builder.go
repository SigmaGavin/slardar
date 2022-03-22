package protobuilder

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gitlab.hobot.cc/aidi/slardar/log"
)

type Protobuilder struct {
	BaseDir        string
	ProjectName    string
	AbsProjectName string
}

func NewProtobuilder() *Protobuilder {
	path, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	projectName := filepath.Base(path)
	return &Protobuilder{BaseDir: path, ProjectName: projectName}
}

func (p *Protobuilder) Build() error {
	err := filepath.Walk("api", func(curpath string, f os.FileInfo, _ error) error {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".proto") {
			return nil
		}
		log.Info("Gen Proto: ", curpath)

		protoVar := []string{"-I", "./api/", "-I", "./third_protos/", "--go_out", "./api", "--go_opt=paths=source_relative", "--gin_out", "./api", "--gin_opt=paths=source_relative"}
		protoVar = append(protoVar, fmt.Sprintf("./%s", curpath))
		cmd := exec.Command("protoc", protoVar...)
		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("protoc execute error: %s, stdout:%s, stderr:%s", err, stdout.String(), stderr.String())
		}
		return nil
	})

	return err
}
