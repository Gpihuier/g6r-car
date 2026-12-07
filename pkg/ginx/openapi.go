package ginx

import (
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/invopop/jsonschema"
	swaggerfiles "github.com/swaggo/files/v2"
)

// Docs 将 OpenAPI 操作与实际 Gin 路由一起登记，启动时只包含当前启用的接口。
type Docs struct{ paths map[string]gin.H }

// NewDocs 为一台 Gin 引擎创建独立的接口目录。
func NewDocs() *Docs { return &Docs{paths: make(map[string]gin.H)} }

// Operation 根据响应类型生成 JSON Schema，并标识需要 Bearer 令牌的接口。
type Operation struct {
	Summary           string
	Output            any
	AdditionalOutputs map[int]any
	Protected         bool
}

func content(media string, schema any) gin.H { return gin.H{media: gin.H{"schema": schema}} }

// Handle 注册业务处理器并从同一路径、方法与 Go 类型生成接口文档。
func (d *Docs) Handle(group *gin.RouterGroup, method, route string, op Operation, handlers ...gin.HandlerFunc) {
	group.Handle(method, route, handlers...)
	parts := strings.Split(path.Join(group.BasePath(), route), "/")
	var parameters []gin.H
	for i, part := range parts {
		name, ok := strings.CutPrefix(part, ":")
		if !ok {
			continue
		}
		parts[i] = "{" + name + "}"
		parameters = append(parameters, gin.H{"name": name, "in": "path", "required": true, "schema": gin.H{"type": "string"}})
	}
	reflector := jsonschema.Reflector{Anonymous: true, DoNotReference: true, AllowAdditionalProperties: true, RequiredFromJSONSchemaTags: true}
	response := gin.H{"description": "成功"}
	response["content"] = content("application/json", reflector.Reflect(op.Output))
	failure := struct {
		Error string `json:"error"`
	}{}
	responses := gin.H{
		"200":     response,
		"default": gin.H{"description": "请求失败", "content": content("application/json", reflector.Reflect(failure))},
	}
	for code, value := range op.AdditionalOutputs {
		responses[strconv.Itoa(code)] = gin.H{
			"description": http.StatusText(code),
			"content":     content("application/json", reflector.Reflect(value)),
		}
	}
	spec := gin.H{"summary": op.Summary, "responses": responses}
	if len(parameters) > 0 {
		spec["parameters"] = parameters
	}
	if op.Protected {
		spec["security"] = []gin.H{{"bearerAuth": []string{}}}
	}

	key := strings.Join(parts, "/")
	if d.paths[key] == nil {
		d.paths[key] = gin.H{}
	}
	d.paths[key][strings.ToLower(method)] = spec
}

// Mount 在 /docs 提供随可执行文件发布的 Swagger UI，并关闭外部校验服务。
func (d *Docs) Mount(engine *gin.Engine, title string) {
	engine.StaticFS("/docs/assets", http.FS(swaggerfiles.FS))
	engine.GET("/docs/openapi.json", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"openapi": "3.1.0", "info": gin.H{"title": title, "version": "1.0"}, "paths": d.paths,
			"components": gin.H{"securitySchemes": gin.H{"bearerAuth": gin.H{"type": "http", "scheme": "bearer"}}}})
	})
	engine.GET("/docs", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!doctype html><html lang="zh-CN"><meta charset="utf-8"><title>API 文档</title><link rel="stylesheet" href="/docs/assets/swagger-ui.css"><div id="swagger-ui"></div><script src="/docs/assets/swagger-ui-bundle.js"></script><script>SwaggerUIBundle({url:"/docs/openapi.json",dom_id:"#swagger-ui",validatorUrl:null})</script></html>`))
	})
}
