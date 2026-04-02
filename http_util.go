package yutils

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// headers := map[string]string{"accept":"application/json"}

// 通用，解决遇到302自动执行跳转的问题
func DoHttpRequest(url, method string, headers map[string]string, cookies map[string]string, body interface{}, respStruct interface{}) (*http.Response, error) {
	method = strings.ToUpper(method)

	//忽略请求的证书是否是CA证书
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: 15 * time.Second, //待验证
	}

	var req *http.Request
	var err error
	if method == "GET" || method == "DELETE" || body == nil {
		req, err = http.NewRequest(method, url, nil)
	} else {
		var bytesData []byte = make([]byte, 0)
		bytesData, err = json.Marshal(body)
		if err == nil {
			req, err = http.NewRequest(method, url, bytes.NewReader(bytesData))
		}
	}
	for k, v := range cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	if err != nil {
		return nil, errors.New("create " + method + " request err, url:" + url + ", err:" + err.Error())
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if resp != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return nil, errors.New("do " + method + " request err, url:" + url + ", err:" + err.Error())
	}
	if resp == nil {
		return nil, errors.New("do " + method + " request err, url:" + url + ", resp is nil")
	}
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return resp, errors.New("read resp body err. url:" + url + ", err: " + err.Error())
	}
	if resp.StatusCode >= 400 {
		return resp, errors.New("status_code >= 400, url:" + url + ", status_code: " + strconv.Itoa(resp.StatusCode) + ", resp: " + string(respBody))
	}
	if respStruct != nil {
		err = json.Unmarshal(respBody, &respStruct)
		if err != nil {
			return resp, fmt.Errorf("unmarshal err:%v, respBody=%v", err, string(respBody))
		}
	}
	return resp, nil
}
