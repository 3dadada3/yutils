package yutils

import (
	"time"
)

// =========================
// 常用格式
// =========================

const (
	LayoutDateTime1 = "2006-01-02 15:04:05"
	LayoutDateTime2 = "20060102150405"
	LayoutDateTime3 = "200601021504"
	LayoutDate      = "2006-01-02"
)

// =========================
// 格式化 & 解析
// =========================
func Format(t time.Time, layout string) string {
	return t.Format(layout)
}

func Parse(layout, value string) (time.Time, error) {
	return time.Parse(layout, value)
}

// =========================
// 时间判断
// =========================

func IsSameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// =========================
// 时间戳转换
// =========================

func FromUnix(sec int64) time.Time {
	return time.Unix(sec, 0)
}

func FromMilli(ms int64) time.Time {
	return time.UnixMilli(ms)
}

// =========================
// 时区处理
// =========================
// loc:Asia/Chongqing
func InLocation(t time.Time, loc string) (time.Time, error) {
	l, err := time.LoadLocation(loc)
	if err != nil {
		return time.Time{}, err
	}
	return t.In(l), nil
}
