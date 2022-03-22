package log

import (
	"fmt"
	"log"
	"sync"

	"github.com/sirupsen/logrus"
)

const (
	Reset  = "\x1b[0m"
	Red    = "\x1b[31m"
	Yellow = "\x1b[33m"
	Green  = "\x1b[32m"
)

type Level int

var ConsoleLogger = Logger{Level: logrus.InfoLevel}

var consoleOnce = &sync.Once{}

func SetLevel(level logrus.Level) {
	consoleOnce.Do(func() {
		ConsoleLogger.Level = level
	})
}

type Logger struct {
	Level logrus.Level
}

func Debug(v ...interface{}) {
	if ConsoleLogger.Level >= logrus.DebugLevel {
		ret := fmt.Sprint(v...)
		log.Println(Yellow, "DBG", Reset, ret)
	}
}

func Debugf(format string, v ...interface{}) {
	if ConsoleLogger.Level >= logrus.DebugLevel {
		ret := fmt.Sprintf(format, v...)
		log.Println(Yellow, "DBG", Reset, ret)
		return
	}
}

func Info(v ...interface{}) {
	if ConsoleLogger.Level >= logrus.InfoLevel {
		ret := fmt.Sprint(v...)
		log.Println(Green, "INF", Reset, ret)
	}
}

func Infof(format string, v ...interface{}) {
	if ConsoleLogger.Level >= logrus.InfoLevel {
		ret := fmt.Sprintf(format, v...)
		log.Println(Green, "INF", Reset, ret)
	}
}

func Error(v ...interface{}) {
	if ConsoleLogger.Level >= logrus.ErrorLevel {
		ret := fmt.Sprint(v...)
		log.Println(Red, "ERR", Reset, ret)
	}
}
