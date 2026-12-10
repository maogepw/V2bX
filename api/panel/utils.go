package panel

import (
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"
)

// Debug 开启 resty 客户端的调试日志输出（排查面板 API 请求时用）。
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

// checkResponse 统一处理面板 API 响应：err 非空时直接返回（此时 res 可能为 nil，
// 故先判 err 再访问 res）；HTTP >= 400 时把响应体附进错误信息。
// （判别注释：Actions 开关切换后测试 push 事件是否恢复触发）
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
