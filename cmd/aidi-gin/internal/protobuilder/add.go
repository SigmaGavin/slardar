package protobuilder

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"text/template"

	"github.com/urfave/cli"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/base"
)

//go:embed default.proto.tpl
var protoTemplate string

func AddProto(c *cli.Context) error {
	base.SetLogLevel(c)
	base.ErrorExit(base.CheckProjectPwd(c))

	input := c.String("path")
	n := strings.LastIndex(input, "/")
	if n == -1 {
		return errors.New("The proto path needs to be hierarchical.")
	}
	path := input[:n]
	fileName := input[n+1:]
	pkgName := strings.ReplaceAll(path, "/", ".")
	p := &Proto{
		Name:         fileName,
		Path:         path,
		Package:      pkgName,
		GoPackage:    base.GoPackage(path),
		Service:      base.ServiceName(fileName),
		ServiceLower: base.ServiceNameLower(fileName),
	}
	return p.Generate()
}

type Proto struct {
	Name         string
	Path         string
	Service      string
	ServiceLower string
	Package      string
	GoPackage    string
}

// Generate generate a proto template.
func (p *Proto) Generate() error {
	body, err := p.execute()
	if err != nil {
		return err
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	to := path.Join(wd, p.Path)
	if _, err := os.Stat(to); os.IsNotExist(err) {
		if err := os.MkdirAll(to, os.ModePerm); err != nil {
			return err
		}
	}
	name := path.Join(to, p.Name)
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		return fmt.Errorf("%s already exists", p.Name)
	}
	return os.WriteFile(name, body, 0o644)
}

func (p *Proto) execute() ([]byte, error) {
	buf := new(bytes.Buffer)
	tmpl, err := template.New("proto").Parse(strings.TrimSpace(protoTemplate))
	if err != nil {
		return nil, err
	}
	if err := tmpl.Execute(buf, p); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
