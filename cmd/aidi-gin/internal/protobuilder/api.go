package protobuilder

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/urfave/cli"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/base"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

func GenApi(c *cli.Context) (err error) {
	base.SetLogLevel(c)
	base.ErrorExit(base.CheckProjectPwd(c))
	base.ErrorExit(base.CheckPrerequisite(c))
	proto := c.String("path")
	errData := c.Bool("err_data")
	err = base.CheckCommand("protoc-gen-go", "protoc-gen-gin", "protoc-gen-openapiv2", "protoc-gen-validate", "protoc-gen-gotag")
	if err != nil {
		cmd := exec.Command("aidi-gin", "upgrade")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err = cmd.Run(); err != nil {
			return err
		}
	}

	if strings.HasSuffix(proto, ".proto") {
		err = generate(proto, errData)
	} else {
		err = walk(proto, errData)
	}
	return err
}

func walk(dir string, errData bool) error {
	if dir == "" {
		dir = "."
	}
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if ext := filepath.Ext(path); ext != ".proto" || strings.HasPrefix(path, "third_protos") {
			return nil
		}
		return generate(path, errData)
	})
}

// generate is used to execute the generate command for the specified proto file
func generate(proto string, errData bool) error {
	input := []string{
		"--proto_path=.",
		"--proto_path=./third_protos/",
	}

	inputExt := []string{
		"--go_out=paths=source_relative:.",
		"--gin_out=paths=source_relative:.",
		"--openapiv2_out=.",
		"--openapiv2_opt=logtostderr=true,json_names_for_fields=false",
	}
	if errData {
		inputExt = append(inputExt, "--gin_opt=err_data=true")
	}

	input = append(input, inputExt...)
	protoBytes, err := os.ReadFile(proto)
	if err == nil && len(protoBytes) > 0 {
		if ok, _ := regexp.Match(`\n[^/]*(import)\s+"validate/validate.proto"`, protoBytes); ok {
			input = append(input, "--validate_out=lang=go,paths=source_relative:.")
		}
	}
	input = append(input, proto)
	fd := exec.Command("protoc", input...)
	fd.Stdout = os.Stdout
	fd.Stderr = os.Stderr
	fd.Dir = "."
	if err := fd.Run(); err != nil {
		return err
	}
	log.Infof("proto: %s", proto)
	return execGoTag(proto)

}

func execGoTag(proto string) error {
	input := []string{
		"--proto_path=.",
		"--proto_path=./third_protos/",
		"--gotag_out=paths=source_relative:.",
		proto,
	}
	_, err := base.RunCommand("protoc", input...)
	return err
}
