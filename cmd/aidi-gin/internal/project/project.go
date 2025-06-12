package project

import (
	"bytes"
	"embed"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/urfave/cli"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/base"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

//go:embed layout
var layout embed.FS

type Config struct {
	ProjectName string
	AbsPath     string
}

type Gen struct {
	Conf *Config
}

func NewProject(c *cli.Context) error {
	base.SetLogLevel(c)
	err := base.CheckOs()
	if err != nil {
		return err
	}
	projectName := c.String("name")

	conf := &Config{ProjectName: projectName}
	absPath, _ := filepath.Abs(conf.ProjectName)
	conf.AbsPath = absPath
	gen := &Gen{Conf: conf}
	return gen.GenProject()
}

func (g *Gen) GenProject() error {
	return g.copyDir("layout", g.Conf.ProjectName)
}

func (g *Gen) copyFile(src, dst string) error {
	var err error

	buf, err := layout.ReadFile(src)
	if err != nil {
		return err
	}
	buf = bytes.ReplaceAll(buf, []byte("{{ .name }}"), []byte(g.Conf.ProjectName))

	err = os.WriteFile(dst, buf, os.ModePerm)
	if err != nil {
		return err
	}
	log.Infof("Gen File: %s", dst)
	return nil
}

func (g *Gen) copyDir(src, dst string) error {
	var err error
	var fds []os.DirEntry

	if err = os.MkdirAll(dst, os.ModePerm); err != nil {
		return err
	}

	if fds, err = layout.ReadDir(src); err != nil {
		return err
	}
	for _, fd := range fds {
		srcfp := path.Join(src, fd.Name())
		dstfp := path.Join(dst, fd.Name())
		if fd.IsDir() {
			log.Debugf("Gen Dir: %s", dstfp)
			if err = g.copyDir(srcfp, dstfp); err != nil {
				return err
			}
		} else {
			dstfp := strings.TrimSuffix(path.Join(dst, fd.Name()), ".tpl")
			if err = g.copyFile(srcfp, dstfp); err != nil {
				return err
			}
		}
	}
	return nil
}
