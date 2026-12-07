package wechat

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSeparateWeChatCodes(t *testing.T) {
	client := Client{AppID: "test-app", Secret: "server-secret", Version: "trial"}
	client.HTTP = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		var payload, mime string
		mime = "application/json"
		switch r.URL.Path {
		case "/sns/jscode2session":
			if r.URL.Query().Get("js_code") != "login-code" || r.URL.Query().Get("appid") != "test-app" {
				t.Fatal("invalid login query")
			}
			payload = `{"openid":"customer","session_key":"private"}`
		case "/cgi-bin/stable_token":
			payload = `{"access_token":"service-token","expires_in":7200}`
		case "/wxa/business/getuserphonenumber":
			b, _ := io.ReadAll(r.Body)
			if r.URL.Query().Get("access_token") != "service-token" || !strings.Contains(string(b), "phone-code") {
				t.Fatal("invalid phone authorization")
			}
			payload = `{"phone_info":{"purePhoneNumber":"13900000000"}}`
		case "/wxa/getwxacodeunlimit":
			b, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(b), `"scene":"qinghe"`) || !strings.Contains(string(b), `"env_version":"trial"`) {
				t.Fatal("incorrect shop link")
			}
			payload = "image"
			mime = "image/png"
		default:
			return nil, fmt.Errorf("unexpected request")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{mime}}, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})}
	ctx := context.Background()
	if id, err := client.Login(ctx, "login-code"); err != nil || id != "customer" {
		t.Fatal(id, err)
	}
	if phone, err := client.Phone(ctx, "phone-code"); err != nil || phone != "13900000000" {
		t.Fatal(phone, err)
	}
	if _, err := client.ShopCode(ctx, "qinghe"); err != nil {
		t.Fatal(err)
	}
}
