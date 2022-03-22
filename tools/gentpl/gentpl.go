package gentpl

import (
	_ "embed"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"gitlab.hobot.cc/aidi/slardar/tools/utils"
)

//go:embed tpls/gomod.tpl
var gomodTpl string

//go:embed tpls/main.tpl
var mainTpl string

//go:embed tpls/configyaml.tpl
var confTpl string

//go:embed tpls/confgo.tpl
var confGoTpl string

//go:embed tpls/proto.tpl
var protoTpl string

//go:embed tpls/svc.tpl
var svcTpl string

//go:embed tpls/model.tpl
var modelTpl string

//go:embed tpls/thirds_protos/google/api/http.tpl
var googleApiHttpTpl []byte

//go:embed tpls/thirds_protos/google/api/annotations.tpl
var googleApiAnnotationsTpl []byte

//go:embed tpls/thirds_protos/google/rpc/code.tpl
var googleRpcCodeTpl []byte

//go:embed tpls/thirds_protos/google/rpc/error_details.tpl
var googleRpcErrorTpl []byte

//go:embed tpls/thirds_protos/google/api/annotations.tpl
var googleRpcStatusTpl []byte

type Config struct {
	ProjectName string
	AbsPath     string
}

type Gen struct {
	Conf *Config
}

func NewGen(c *Config) *Gen {
	absPath, _ := filepath.Abs(c.ProjectName)
	c.AbsPath = absPath
	return &Gen{Conf: c}
}

func (g *Gen) ProjectSkeleton() error {
	utils.MkdirIfNotExist(g.Conf.ProjectName)
	utils.ErrorExit(g.GenMod())
	utils.ErrorExit(g.GenMain())
	utils.ErrorExit(g.GenConf())
	utils.ErrorExit(g.GenThirdProtos())

	return g.GenBaseExample()
}

func (g *Gen) GenThirdProtos() error {
	googleApiPath := path.Join(g.Conf.ProjectName, "third_protos", "google", "api")
	utils.MkdirIfNotExist(googleApiPath)
	an_proto := path.Join(googleApiPath, "annotations.proto")
	utils.WriteFile(an_proto, googleApiAnnotationsTpl)

	http_proto := path.Join(googleApiPath, "http.proto")
	utils.WriteFile(http_proto, googleApiHttpTpl)

	googleRpcPath := path.Join(g.Conf.ProjectName, "third_protos", "google", "rpc")
	utils.MkdirIfNotExist(googleRpcPath)

	code_proto := path.Join(googleRpcPath, "code.proto")
	utils.WriteFile(code_proto, googleRpcCodeTpl)

	status_proto := path.Join(googleRpcPath, "proto.proto")
	utils.WriteFile(status_proto, googleRpcStatusTpl)

	error_proto := path.Join(googleRpcPath, "error_details.proto")

	return utils.WriteFile(error_proto, googleRpcErrorTpl)

}

func (g *Gen) GenBaseExample() error {
	moduleName := "hello"
	return g.NewModule(moduleName)
}

func (g *Gen) NewModule(moduleName string) error {
	//TODO: validate moduleName
	utils.ErrorExit(g.genApiProto(moduleName))
	utils.ErrorExit(g.genService(moduleName))
	utils.ErrorExit(g.genModel(moduleName))
	return nil
}

func (g *Gen) genApiProto(moduleName string) error {
	dirName := path.Join(g.Conf.ProjectName, "api", moduleName)
	utils.MkdirIfNotExist(dirName)
	protoFile := path.Join(dirName, moduleName+".proto")
	apiMap := map[string]string{"name": g.Conf.ProjectName, "modulename": moduleName}

	return g.CreateFileFromTpl(protoFile, protoTpl, apiMap)
}

func (g *Gen) genService(moduleName string) error {
	dirName := path.Join(g.Conf.ProjectName, "service", moduleName)
	utils.MkdirIfNotExist(dirName)
	svcFile := path.Join(dirName, moduleName+"svc.go")
	svcMap := map[string]string{"name": g.Conf.ProjectName, "modulename": moduleName, "modulenameCamel": strings.Title(moduleName)}
	return g.CreateFileFromTpl(svcFile, svcTpl, svcMap)
}

func (g *Gen) genModel(moduleName string) error {
	dirName := path.Join(g.Conf.ProjectName, "model", moduleName)
	utils.MkdirIfNotExist(dirName)
	svcFile := path.Join(dirName, moduleName+".go")
	return g.CreateFileFromTpl(svcFile, modelTpl, map[string]string{"modulename": moduleName})
}

func (g *Gen) GenMod() error {
	fileName := path.Join(g.Conf.ProjectName, "go.mod")
	return g.CreateFileFromTpl(fileName, gomodTpl, map[string]string{"name": g.Conf.ProjectName})
}

func (g *Gen) GenConf() error {
	dirName := path.Join(g.Conf.ProjectName, "conf")
	err := utils.MkdirIfNotExist(dirName)
	if err != nil {
		return err
	}
	configGo := path.Join(dirName, "conf.go")
	g.CreateFileFromTpl(configGo, confGoTpl, map[string]string{"name": g.Conf.ProjectName})

	fileName := path.Join(dirName, "config.yaml")
	return g.CreateFileFromTpl(fileName, confTpl, nil)

}

func (g *Gen) GenMain() error {
	dirName := path.Join(g.Conf.ProjectName, "cmd")
	err := utils.MkdirIfNotExist(dirName)
	if err != nil {
		return err
	}
	fileName := path.Join(dirName, "main.go")
	return g.CreateFileFromTpl(fileName, mainTpl, map[string]string{"name": g.Conf.ProjectName})
}

func (g *Gen) CreateFileFromTpl(fileName string, tpl string, execObj interface{}) error {
	f, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer f.Close()
	tmpl, err := template.New("Gen").Parse(strings.TrimSpace(tpl))
	if err != nil {
		return err
	}

	if err := tmpl.Execute(f, execObj); err != nil {
		return err
	}
	return nil
}
