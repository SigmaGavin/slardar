package upgrade

import (
	"github.com/urfave/cli"
	"gitlab.hobot.cc/aidi/slardar/cmd/aidi-gin/internal/base"
)

func Upgrade(c *cli.Context) error {
	return base.GoInstall(
		"google.golang.org/protobuf/cmd/protoc-gen-go",
		"gitlab.hobot.cc/aidi/antares/protoc-gen-gin",
		"github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2",
		"github.com/envoyproxy/protoc-gen-validate",
	)
}
