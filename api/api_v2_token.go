package api

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dromara/carbon/v2"
	"github.com/seth-shi/go-v2ex/v3/g"
	"github.com/seth-shi/go-v2ex/v3/pkg"
	"github.com/seth-shi/go-v2ex/v3/response"
)

type TokenVerifyResult struct {
	Username   string
	DaysLeft   int64
	Scope      string
	Pro        bool
	Err        error
}

func (cli *v2exClient) GetToken(ctx context.Context) tea.Cmd {
	return func() tea.Msg {
		var res response.V2Token
		_, err := cli.client.R().
			SetContext(ctx).
			SetResult(&res).
			Get("/api/v2/token")

		if err != nil {
			return errorWrapper("令牌", err)
		}

		// 准备过期的话, 发送提醒
		expireAt := carbon.CreateFromTimestamp(res.Result.Created + res.Result.Expiration)
		if !carbon.Now().AddDays(14).Gte(expireAt) {
			return nil
		}

		return errorWrapper("令牌", fmt.Errorf("将在%s过期,请注意更换", expireAt.String()))
	}
}

// VerifyCredentials tests a candidate token & proxy configuration live without mutating global config.
func VerifyCredentials(ctx context.Context, token, proxy string, timeout uint) tea.Cmd {
	token = strings.TrimSpace(token)
	proxy = strings.TrimSpace(proxy)
	return func() tea.Msg {
		if token == "" {
			return TokenVerifyResult{Err: fmt.Errorf("请先输入认证令牌")}
		}
		baseCfg := *g.Config.Get()
		baseCfg.Token = token
		baseCfg.Proxy = proxy
		if timeout > 0 {
			baseCfg.Timeout = timeout
		}
		tempClient := pkg.NewHTTPClient(&baseCfg).
			SetBaseURL(baseUrl).
			AddResponseMiddleware(apiErrorHandler)
		if baseCfg.IsMockEnv() {
			tempClient.SetTransport(&pkg.MockRoundTripper{Mock: mockApiResp})
		}
		authHeader := "Bearer " + token

		var meRes response.MeResponse
		_, err := tempClient.R().
			SetContext(ctx).
			SetHeader("Authorization", authHeader).
			SetResult(&meRes).
			Get("/api/v2/member")
		if err != nil {
			return TokenVerifyResult{Err: err}
		}

		var tokRes response.V2Token
		_, tokErr := tempClient.R().
			SetContext(ctx).
			SetHeader("Authorization", authHeader).
			SetResult(&tokRes).
			Get("/api/v2/token")

		var daysLeft int64 = -1
		scope := "everything"
		if tokErr == nil && tokRes.Result.Created > 0 {
			expireAt := tokRes.Result.Created + tokRes.Result.Expiration
			remaining := expireAt - carbon.Now().Timestamp()
			if remaining > 0 {
				daysLeft = remaining / 86400
			} else {
				daysLeft = 0
			}
			if tokRes.Result.Scope != "" {
				scope = tokRes.Result.Scope
			}
		}
		if meRes.Result.Id > 0 {
			g.Me.Set(meRes.Result)
		}
		return TokenVerifyResult{
			Username: meRes.Result.Username,
			DaysLeft: daysLeft,
			Scope:    scope,
			Pro:      meRes.Result.Pro > 0,
		}
	}
}
