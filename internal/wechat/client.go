package wechat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Client struct {
	AppID, Secret, Version string
	HTTP                   *http.Client
	mu                     sync.Mutex
	token                  string
	expiry                 time.Time
}
type response struct {
	ErrCode  int    `json:"errcode"`
	OpenID   string `json:"openid"`
	Token    string `json:"access_token"`
	Lifetime int    `json:"expires_in"`
	Phone    struct {
		Number string `json:"purePhoneNumber"`
	} `json:"phone_info"`
}

func (c *Client) call(ctx context.Context, path string, q url.Values, body any) ([]byte, string, error) {
	if c.AppID == "" || c.Secret == "" {
		return nil, "", errors.New("请先配置微信小程序凭据")
	}
	method := http.MethodGet
	var r io.Reader
	if body != nil {
		method = http.MethodPost
		b, err := json.Marshal(body)
		if err != nil {
			return nil, "", err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://api.weixin.qq.com"+path+"?"+q.Encode(), r)
	if err != nil {
		return nil, "", err
	}
	if r != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", errors.New("微信服务暂时无法连接")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, "", fmt.Errorf("微信服务返回 HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	return b, res.Header.Get("Content-Type"), err
}

func (c *Client) json(ctx context.Context, path string, q url.Values, body any) (response, error) {
	var out response
	b, _, err := c.call(ctx, path, q, body)
	if err != nil {
		return out, err
	}
	if err = json.Unmarshal(b, &out); err != nil {
		return out, err
	}
	if out.ErrCode != 0 {
		return out, fmt.Errorf("微信接口错误 %d", out.ErrCode)
	}
	return out, nil
}

// Login 用临时登录码换取当前 AppID 下的 openid，供应用签发自己的会话。
func (c *Client) Login(ctx context.Context, code string) (string, error) {
	o, err := c.json(ctx, "/sns/jscode2session", url.Values{"appid": {c.AppID}, "secret": {c.Secret}, "js_code": {code}, "grant_type": {"authorization_code"}}, nil)
	if err == nil && o.OpenID == "" {
		err = errors.New("微信未返回用户身份")
	}
	return o.OpenID, err
}

func (c *Client) access(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.expiry) {
		return c.token, nil
	}
	o, err := c.json(ctx, "/cgi-bin/stable_token", nil, map[string]string{"appid": c.AppID, "secret": c.Secret, "grant_type": "client_credential"})
	if err != nil {
		return "", err
	}
	if o.Token == "" {
		return "", errors.New("微信凭据为空")
	}
	c.token = o.Token
	c.expiry = time.Now().Add(time.Duration(o.Lifetime-120) * time.Second)
	return c.token, nil
}

// Phone 接收用户同意授权手机号时产生的独立凭证，返回可填入预约表单的号码。
func (c *Client) Phone(ctx context.Context, code string) (string, error) {
	t, err := c.access(ctx)
	if err != nil {
		return "", err
	}
	o, err := c.json(ctx, "/wxa/business/getuserphonenumber", url.Values{"access_token": {t}}, map[string]string{"code": code})
	if err == nil && o.Phone.Number == "" {
		err = errors.New("未获取手机号，请手动填写")
	}
	return o.Phone.Number, err
}

// ShopCode 将店铺标识写入小程序码的 scene，使扫码者直接进入该店展厅。
func (c *Client) ShopCode(ctx context.Context, slug string) ([]byte, error) {
	t, err := c.access(ctx)
	if err != nil {
		return nil, err
	}
	b, ct, err := c.call(ctx, "/wxa/getwxacodeunlimit", url.Values{"access_token": {t}}, map[string]any{"scene": slug, "page": "pages/shop/index", "env_version": c.Version, "check_path": c.Version == "release"})
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(ct, "image/") {
		var o response
		_ = json.Unmarshal(b, &o)
		return nil, fmt.Errorf("微信店铺码生成失败（%d）", o.ErrCode)
	}
	return b, nil
}
