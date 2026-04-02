package yutils

import (
	"bytes"
	"fmt"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
)

var Logger = logrus.New()

type MyFormatter struct {
}

func (m *MyFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	var b *bytes.Buffer
	if entry.Buffer != nil {
		b = entry.Buffer
	} else {
		b = &bytes.Buffer{}
	}

	timestamp := entry.Time.Format("2006-01-02 15:04:05")
	newLog := ""
	if entry.HasCaller() {
		newLog = fmt.Sprintf("[%s][%s][%s:%d]: %s\n", entry.Level, timestamp, entry.Caller.Function, entry.Caller.Line, entry.Message)
	} else {
		newLog = fmt.Sprintf("[%s][%s]: %s\n", entry.Level, timestamp, entry.Message)
	}

	b.WriteString(newLog)
	return b.Bytes(), nil
}

func LogInit(logLevel, logPath string) {
	writer, err := rotatelogs.New(
		logPath+"%Y%m%d%H%M%S.log",
		rotatelogs.WithLinkName(logPath),
		rotatelogs.WithRotationCount(10),
		rotatelogs.WithRotationSize(1024*1024*100), //1024=1kb 1024*1024=1Mb
	)
	if err != nil {
		panic("init log error:" + err.Error())
	}

	Logger.SetOutput(writer)
	Logger.SetReportCaller(true)
	Logger.SetFormatter(&MyFormatter{})
	if logLevel == "info" {
		Logger.SetLevel(logrus.InfoLevel)
	} else if logLevel == "debug" {
		Logger.SetLevel(logrus.DebugLevel)
	} else {
		Logger.SetLevel(logrus.ErrorLevel)
	}
}
