package protobuilder

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path"
	"strings"
	"text/template"

	"github.com/emicklei/proto"
	"github.com/urfave/cli"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/base"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

//go:embed default.svc.tpl
var serviceTemplate string

func GenSvc(c *cli.Context) error {
	base.SetLogLevel(c)
	base.ErrorExit(base.CheckProjectPwd(c))

	input := c.String("path")
	inputList := strings.Split(input, "/")
	if len(inputList) < 2 {
		return fmt.Errorf("The proto path needs to be hierarchical.")
	}

	inputModel := inputList[len(inputList)-2]

	defaultTargetDir := fmt.Sprintf("service/%s", inputModel)
	targetDir := c.String("target_path")
	if targetDir == "" {
		targetDir = defaultTargetDir
	}

	base.ErrorExit(base.MkdirIfNotExist(targetDir))

	file, thiserr := os.Open(input)
	if thiserr != nil {
		return thiserr
	}
	defer file.Close()

	fileP := proto.NewParser(file)
	parsedProto, thiserr := fileP.Parse()
	if thiserr != nil {
		return thiserr
	}

	var (
		protoPackage string
		services     []*Service
	)
	proto.Walk(parsedProto,
		proto.WithOption(func(option *proto.Option) {
			if option.Name == "go_package" {
				protoPackage = strings.Split(option.Constant.Source, ";")[0]
				log.Info(protoPackage)
			}
		}),

		proto.WithService(func(service *proto.Service) {
			protoService := &Service{
				Service:           service.Name,
				TargetPackageName: inputModel,
				Package:           protoPackage,
			}
			for _, e := range service.Elements {
				rpc, typeOk := e.(*proto.RPC)
				response := "*pb." + rpc.ReturnsType
				if rpc.StreamsReturns {
					response = "[]" + response
				}
				if typeOk {
					protoService.Methods = append(protoService.Methods, &Method{
						Service: service.Name, Name: rpc.Name, Request: rpc.RequestType,
						Reply: response,
					})
				}
			}
			services = append(services, protoService)
		}),
	)

	for _, singleService := range services {
		generatedGoFile := path.Join(targetDir, strings.ToLower(singleService.Service)+".go")
		if _, err := os.Stat(generatedGoFile); !os.IsNotExist(err) {
			log.Error(fmt.Errorf("%s already exists: %s\n", singleService.Service, generatedGoFile))
			continue
		}
		b, err := singleService.execute()
		if err != nil {
			return err
		}
		if err := os.WriteFile(generatedGoFile, b, 0o644); err != nil {
			return err
		}
		log.Infof("Gen svc: %s", generatedGoFile)
	}
	return nil
}

// Service is a proto Service.
type Service struct {
	TargetPackageName string
	Package           string
	Service           string
	Methods           []*Method
	GoogleEmpty       bool
	UseIO             bool
	UseContext        bool
}

// Method is a proto Method.
type Method struct {
	Service string
	Name    string
	Request string
	Reply   string
}

func (m *Method) ReplyToReturn() string {
	if strings.HasPrefix(m.Reply, "[]") {
		return m.Reply
	} else {
		return "&" + m.Reply[1:]
	}

}

func (s *Service) execute() ([]byte, error) {
	buf := new(bytes.Buffer)

	tmpl, err := template.New("service").Parse(serviceTemplate)
	if err != nil {
		return nil, err
	}
	if err := tmpl.Execute(buf, s); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
