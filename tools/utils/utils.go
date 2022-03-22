package utils

import (
	"os"

	"gitlab.hobot.cc/aidi/slardar/log"
)

func MkdirIfNotExist(dir string) error {
	if len(dir) == 0 {
		return nil
	}

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return os.MkdirAll(dir, os.ModePerm)
	}

	return nil
}

func WriteFile(path string, contents []byte) error {
	docs, err := os.Create(path)
	if err != nil {
		return err
	}
	defer docs.Close()
	_, err = docs.Write(contents)
	return err

}

func ErrorExit(err error) {
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}
}
