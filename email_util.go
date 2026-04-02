package yutils

import (
	"fmt"
	"gopkg.in/gomail.v2"
	"strconv"
)

func SendMail(userName, authCode, host, portStr, mailTo, sendName string, subject, body string) error {
	// @function :  发送邮件
	// @params   :  userName:发件人邮箱
	// @params   :  authCode:密钥
	// @params   :  host:发件邮箱服务器.ex:mail.qq.com
	// @params   :  portStr:端口
	// @params   :  mailTo:收件人邮箱
	// @params   :  sendName:随意
	// @params   :  subject: 主题
	// @params   :  body:内容
	// @time     :  2023-02-03 09:19:25
	port, _ := strconv.Atoi(portStr)
	m := gomail.NewMessage()
	m.SetHeader("From", m.FormatAddress(userName, sendName))
	m.SetHeader("To", mailTo)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)
	d := gomail.NewDialer(host, port, userName, authCode)
	err := d.DialAndSend(m)
	fmt.Printf("err: %v\n", err)
	return err
}
