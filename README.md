# go-study

学习用 Go HTTP 服务。已去掉原项目相关代码，只保留分层框架和一条 demo 样例。

## 启动

```bash
go run .
```

默认读取 `conf/config.yaml`。配置项已留空，按需填写。端口未填时使用 `8080`。

## 接口

- 健康检查：`GET /health`
- 样例：`GET /api/v1/demo/hello?name=world`
- Swagger：`GET /swagger/index.html`

如果填写了 `system.router-prefix`，上述路径前会加上该前缀。

## 分层

`router -> api -> service -> biz -> model`

样例代码：

- `internal/router/demorouter`
- `internal/api/v1/demoapi`
- `internal/service/demoservice`
- `internal/biz/demobiz`
- `internal/model/demomodel`
