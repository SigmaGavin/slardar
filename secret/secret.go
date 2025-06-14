package secret

import (
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/spf13/viper"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/nacos"

	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
)

var once sync.Once
var v *viper.Viper

// Init retrieve database information from secret store
func Init() {
	once.Do(func() {
		fileName := "secret"
		filePath := filepath.Join("/tmp/nacos", fileName)
		os.Mkdir("/tmp/nacos", 0755)
		cc := &constant.ClientConfig{
			NamespaceId:         "infra",
			AppName:             env.AppName,
			NotLoadCacheAtStart: true,
			TimeoutMs:           3000,
			LogLevel:            "info",
			LogDir:              "/tmp/nacos/log",
			CacheDir:            "/tmp/nacos/cache",
			RotateTime:          "12h",
			MaxAge:              3,
			Username:            "nacos_infra_readonly",
			Password:            "YGF0muaG4mQOrUfd",
		}
		var serverConf constant.ServerConfig
		if env.UseUserNacosConf() {
			serverConf = constant.ServerConfig{
				Scheme:      env.NacosScheme,
				ContextPath: env.NacosContext,
				IpAddr:      env.NacosIPAddr,
				Port:        uint64(env.NacosPort),
			}
		} else {
			sc, ok := nacos.SCMap[env.ServiceMode]
			if !ok {
				log.Fatal("get nacos service config error")
			}
			serverConf = sc
		}
		log.Printf("using nacos service config: %+v", serverConf)
		cli, err := clients.NewConfigClient(vo.NacosClientParam{
			ClientConfig:  cc,
			ServerConfigs: []constant.ServerConfig{serverConf},
		})
		if err != nil {
			log.Fatal("get nacos config client error: " + err.Error())
		}
		content, err := cli.GetConfig(vo.ConfigParam{
			DataId: fileName,
			Group:  "DEFAULT_GROUP",
		})
		if err != nil {
			log.Fatal("get nacos config error: " + err.Error())
		}
		err = ioutil.WriteFile(filePath, []byte(content), 0644)
		if err != nil {
			log.Fatal("write secret file error: " + err.Error())
		}
		v = viper.New()
		v.SetConfigName(fileName)
		v.SetConfigType("yaml")
		v.AddConfigPath("/tmp/nacos/")
		if err := v.ReadInConfig(); err != nil {
			log.Fatal("viper read config error: " + err.Error())
		}
		return
	})
	return
}

func GetString(key string) string {
	return v.GetString(key)
}

func GetStringArray(key string) []string {
	return v.GetStringSlice(key)
}

func GetStringMap(key string) map[string]string {
	return v.GetStringMapString(key)
}
