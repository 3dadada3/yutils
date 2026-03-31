package yutils

import (
	"time"
)

const timeFormat = "2006-01-02 15:04:05"
const timeFormatStr = "20060102150405"
const timeFormatMinute = "200601021504"
const dateFomat = "2006-01-02"

func TimeToStr(t time.Time) string {
	return t.Format(timeFormat)
}

func TimeToStrAll(t time.Time) string {
	return t.Format(timeFormatStr)
}

func TimeToStrMinute(t time.Time) string {
	return t.Format(timeFormatMinute)
}

func StrToTime(str string) (time.Time, error) {
	return time.Parse(timeFormat, str)
}

func NowTimeStr() string {
	return time.Now().Format(timeFormat)
}

func GetUTCTimestamp() int64 {
	return time.Now().UnixMilli() - 8*60*60*1000
}

func StrToDate(str string) (time.Time, error) {
	return time.Parse(dateFomat, str)
}

func GetNowDate() string {
	return time.Now().Format(dateFomat)
}

func GetTomorrowDate() string {
	return time.Now().AddDate(0, 0, 1).Format(dateFomat)
}

func GetAfterTomorrowDate() string {
	return time.Now().AddDate(0, 0, 2).Format(dateFomat)
}