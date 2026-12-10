package panel

import (
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"
)

// Debug set the client debug for client
func (c *Client) Debug() {
	c.client.SetDebug(true)
}

// assembleURL 拼接面板地址与 API 路径，仅用于错误信息展示。
// 不能用 path.Join：它会把 "https://" 的双斜杠折叠成单斜杠，
// 导致报错里出现 "https:/example.com/..." 这样的残缺 URL。
func (c *Client) assembleURL(path string) string {
	return strings.TrimRight(c.APIHost, "/") + path
}
func (c *Client) checkResponse(res *resty.Response, path string, err error) error {
	if err != nil {
		return fmt.Errorf("request %s failed: %s", c.assembleURL(path), err)
	}
	if res.StatusCode() >= 400 {
		body := res.Body()
		return fmt.Errorf("request %s failed: %s", c.assembleURL(path), string(body))
	}
	return nil
}
