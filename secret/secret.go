package secret

import (
	"log"
	"os"
	"sync"

	"gitlab.hobot.cc/aidi/slardar/nacos"
	"gopkg.in/yaml.v2"

	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
	"gitlab.hobot.cc/aidi/slardar/env"
)

var once sync.Once
var secrets map[string][]string

// Get retrieve database information from secret store
// for mysql, return a connection string like user:password@tcp(xx.xxx.xxx.xx:3306)/db_name
// for redis, return four string like "xx.xxx.xxx.xx:6379,yy.yyy.yyy.yy:6379,zz.zzz.zzz.zz:6379", "password", "db_index", "master"
// the last string indicate the redis cluster mode, for master-slave it returns master, for sentinel, in returns empty
// for mongo, return a connection string like user:password@xx.xxx.xxx.xx:27017,yy.yyy.yyy.yy:27017,zz.zzz.zzz.zz:27017/db_name
func Get(key string) []string {
	once.Do(func() {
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
			DataId: "secret",
			Group:  "DEFAULT_GROUP",
		})
		if err != nil {
			log.Fatal("get nacos config error: " + err.Error())
		}
		err = yaml.Unmarshal([]byte(content), &secrets)
		if err != nil {
			log.Fatal("yaml unmarshall error: " + err.Error())
		}
		return
	})
	return secrets[key]
}
