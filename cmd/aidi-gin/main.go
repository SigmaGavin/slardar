package main

import (
	"os"

	"github.com/urfave/cli"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/base"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/project"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/protobuilder"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/upgrade"
)

var commands = []cli.Command{
	{
		Name:   "new",
		Usage:  "Create a new project service skeleton",
		Action: project.NewProject,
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
		Name:   "upgrade",
		Usage:  "Upgrade the aidi-gin dependencies",
		Action: upgrade.Upgrade,
	},
	{
		Name:  "proto",
		Usage: "Generate api and svc go codes",
		Subcommands: []cli.Command{
			{
				Name:        "add",
				Description: "Create a proto with template",
				Action:      protobuilder.AddProto,
				Flags: []cli.Flag{
					cli.StringFlag{
						Name:     "path, p",
						Required: true,
						Usage:    "`Path` of the proto file which will be generated",
					},
					cli.BoolFlag{
						Name:  "dlog, l",
						Usage: "Display the debug log",
					},
				},
			},
			{
				Name:        "api",
				Description: "Generate api go code based the `path`",
				Action:      protobuilder.GenApi,
				Flags: []cli.Flag{
					cli.StringFlag{
						Name:     "path, p",
						Required: true,
						Usage:    "`Path` of the proto file or the proto files directory",
					},
					cli.BoolFlag{
						Name:  "dlog, l",
						Usage: "Display the debug log",
					},
					cli.BoolFlag{
						Name:  "err_data, e",
						Usage: "whether to return data when error occurs",
					},
				},
			},
			{
				Name:        "svc",
				Action:      protobuilder.GenSvc,
				Description: "Generate service go code based the `path`",
				Flags: []cli.Flag{
					cli.StringFlag{
						Name:     "path, p",
						Required: true,
						Usage:    "`Path` of the proto file",
					},
					cli.StringFlag{
						Name:  "target_path, t",
						Usage: "`Target path` of the go code where to write",
					},
					cli.BoolFlag{
						Name:  "dlog, l",
						Usage: "Display the debug log",
					},
				},
			},
		},
	},
}

func main() {
	app := cli.NewApp()
	app.Version = internal.Version
	app.Usage = "a cli tool to generate server framework based Gin with proto"
	app.Commands = commands
	if err := app.Run(os.Args); err != nil {
		base.ErrorExit(err)
	}
}
