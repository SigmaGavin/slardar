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
	"gitlab.hobot.cc/aidi/slardar/cmd/aidi-gin/internal/base"
	"gitlab.hobot.cc/aidi/slardar/log"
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

	reader, err := os.Open(input)
	if err != nil {
		return err
	}
	defer reader.Close()

	parser := proto.NewParser(reader)
	definition, err := parser.Parse()
	if err != nil {
		return err
	}

	var (
		pkg string
		res []*Service
	)
	proto.Walk(definition,
		proto.WithOption(func(o *proto.Option) {
			if o.Name == "go_package" {
				pkg = strings.Split(o.Constant.Source, ";")[0]
				log.Info(pkg)
			}
		}),

		proto.WithService(func(s *proto.Service) {
			cs := &Service{
				Package:           pkg,
				Service:           s.Name,
				TargetPackageName: inputModel,
			}
			for _, e := range s.Elements {
				r, ok := e.(*proto.RPC)
				reply := "*pb." + r.ReturnsType
				if r.StreamsReturns {
					reply = "[]" + reply
				}
				if ok {
					cs.Methods = append(cs.Methods, &Method{
						Service: s.Name, Name: r.Name, Request: r.RequestType,
						Reply: reply,
					})
				}
			}
			res = append(res, cs)
		}),
	)

	for _, s := range res {
		to := path.Join(targetDir, strings.ToLower(s.Service)+".go")
		if _, err := os.Stat(to); !os.IsNotExist(err) {
			log.Error(fmt.Errorf("%s already exists: %s\n", s.Service, to))
			continue
		}
		b, err := s.execute()
		if err != nil {
			return err
		}
		if err := os.WriteFile(to, b, 0o644); err != nil {
			return err
		}
		log.Infof("Gen svc: %s", to)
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
