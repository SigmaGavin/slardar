package upgrade

import (
	"github.com/urfave/cli"
	"gitlab.hobot.cc/aidi/slardar/cmd/aidi-gin/internal/base"
)

func Upgrade(c *cli.Context) error {
	return base.GoInstall(
		"google.golang.org/protobuf/cmd/protoc-gen-go@latest",
		"github.com/x-lambda/protoc-gen-gin@latest",
	)
}
