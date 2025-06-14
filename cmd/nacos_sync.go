package main

import (
	"context"
	"io/ioutil"
	"path/filepath"
	"strings"

	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/nacos"

	"github.com/spf13/cobra"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

var user string
var password string

func main() {
	log.Init()
	rootCmd := &cobra.Command{
		Use:          "nacos_sync",
		Short:        `auto sync nacos conf to remote server, make sure you exec it in nacos/conf dir`,
		Long:         `auto sync nacos conf to remote server, make sure you exec it in nacos/conf dir`,
		Example:      "nacos_sync aidi.model/aidi.dev-train.uniapi -u nacos -p nacos",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.TODO()
			if len(args) != 1 {
				log.Get(ctx).Fatal("wrong input param")
			}
			// 获取namespace和dataid
			argsList := strings.Split(args[0], "/")
			if len(argsList) != 2 {
				log.Get(ctx).Fatal("wrong input param")
			}
			namespace := argsList[0]
			namespace = strings.TrimPrefix(namespace, "aidi.")
			dataID := argsList[1]
			group := "DEFAULT_GROUP"

			// 判断是在测试环境还是线上
			absPath, _ := filepath.Abs(args[0])
			if strings.Contains(absPath, "4rdsconf") {
				if strings.Contains(absPath, "prod") {
					env.ServiceMode = env.ProdMode
				} else {
					env.ServiceMode = env.TestMode
				}
			} else {
				if strings.Contains(absPath, "prod") {
					env.ServiceMode = env.SaasProdMode
				} else {
					env.ServiceMode = env.SaasTestMode
				}
			}
			content, err := ioutil.ReadFile(args[0])
			if err != nil {
				log.Get(ctx).Fatal("read conf content error: " + err.Error())
			}

			// 拉取nacos远程配置
			cc := &constant.ClientConfig{
				NamespaceId: namespace,
				TimeoutMs:   3000,
				Username:    user,
				Password:    password,
				LogLevel:    "debug",
			}
			sc, ok := nacos.SCMap[env.ServiceMode]
			if !ok {
				log.Get(ctx).Fatal("get nacos service config error")
			}
			cli, err := clients.NewConfigClient(vo.NacosClientParam{
				ClientConfig:  cc,
				ServerConfigs: []constant.ServerConfig{sc},
			})
			if err != nil {
				log.Get(ctx).Fatal("get nacos config client error: " + err.Error())
			}

			log.Get(ctx).Infof("update nacos conf, using host %s, namespace %s, dataID %s, group %s, user %s, password %s", sc.IpAddr, namespace, dataID, group, user, password)
			suc, err := cli.PublishConfig(vo.ConfigParam{
				DataId:  dataID,
				Group:   group,
				Type:    vo.YAML,
				Content: string(content),
			})
			if err != nil {
				log.Get(ctx).Fatal("publish nacos config error: " + err.Error())
			}
			if !suc {
				log.Get(ctx).Fatal("publish nacos config failed")
			}
			log.Get(ctx).Info("success")
			return nil
		},
	}
	flagSet := rootCmd.Flags()
	flagSet.StringVarP(&user, "user", "u", "nacos", "set user")
	flagSet.StringVarP(&password, "password", "p", "", "set password")
	rootCmd.MarkFlagRequired("password")
	rootCmd.ExecuteC()
}
