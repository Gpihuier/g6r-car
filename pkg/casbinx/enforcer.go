// Package casbinx 从随应用发布的模型与策略创建并发安全的权限判断器。
package casbinx

import (
	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist/string-adapter"
)

// New 解析内嵌策略文本，配置错误会在路由开始接收请求之前返回。
func New(modelText, policies string) (*casbin.SyncedEnforcer, error) {
	m, err := model.NewModelFromString(modelText)
	if err != nil {
		return nil, err
	}
	return casbin.NewSyncedEnforcer(m, stringadapter.NewAdapter(policies))
}
