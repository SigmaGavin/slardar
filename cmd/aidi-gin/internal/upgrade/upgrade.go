package upgrade

import (
	"github.com/urfave/cli"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/cmd/aidi-gin/internal/base"
)

func Upgrade(c *cli.Context) error {
	return base.GoInstall(
		"google.golang.org/protobuf/cmd/protoc-gen-go",
		"github.com/x-lambda/protoc-gen-gin",
		"github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2",
		"github.com/envoyproxy/protoc-gen-validate",
		"github.com/srikrsna/protoc-gen-gotag",
	)
}
