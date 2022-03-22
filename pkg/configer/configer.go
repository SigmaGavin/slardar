package configer

import (
	"io/ioutil"

	"gopkg.in/yaml.v2"
)

func ParseConfig(configPath string, obj interface{}) error {
	confFile, err := ioutil.ReadFile(configPath)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(confFile, &obj)

}
