# 车序 · 二手车 SaaS Demo

一个微信小程序服务多家独立车行。车商用手机拍照发布，买家从好友分享的车辆卡片或店铺码进入，微信登录后预约看车。车商在手机工作台或电脑后台处理预约，买家在「我的预约」查看进度。

## 在本机启动

本项目使用 Go 1.27.4、Gin、GORM、MySQL 8 和 Vue 3。小程序使用 uni-app。以下命令都从仓库根目录运行。

已有 Go 1.27.4、Docker Desktop、`mysql:8.0` 和 `node:18.20.8` 镜像时，可以直接运行：

```sh
./devlops/build-local.sh
```

脚本使用本机 Go 交叉编译 Linux 可执行文件，用 Node 容器构建网页，并通过 Compose 启动。首次构建需要下载项目依赖。也支持全部在 Docker 内构建：

```sh
docker compose -f devlops/docker-compose.yml up -d --build
```

打开 [电脑管理后台](http://127.0.0.1:8080)。本地默认只监听回环地址。数据库和上传照片分别保存在 Compose 命名卷中。停止演示可运行 `docker compose -f devlops/docker-compose.yml stop`，再次运行 `docker compose -f devlops/docker-compose.yml up -d --no-build` 即可恢复。数据库首次启动时载入样车和账号。

| 车行 | 本地账号 | 本地密码 | 店铺参数 |
| --- | --- | --- | --- |
| 青禾车行 | qinghe | GarageDemo2026! | shop=qinghe |
| 远山车行 | yuanshan | GarageDemo2026! | shop=yuanshan |

## 导入微信开发者工具

使用同一个 Node 镜像构建小程序：

```sh
docker run --rm -v "$PWD/miniapp:/work" -w /work node:18.20.8 sh -c 'npm ci && npm run build:mp-weixin'
```

在微信开发者工具中导入 `miniapp/dist/build/mp-weixin`。本地输出使用测试 AppID，并连接 `http://127.0.0.1:8080`。在工具的本地设置中允许调试本地 HTTP 地址。打开首页选择演示店铺，也可添加编译条件，启动页设为 `pages/shop/index`，参数填 `shop=qinghe`。

1. 电脑登录青禾车行，在「店铺设置」生成一次性员工绑定码，有效期 10 分钟。
2. 小程序进入青禾车行，在「我的」登录，选择「本地演示 · 员工」，输入绑定码。进入商家工作台，录入车辆资料、上传照片、保存草稿，再发布。首张照片用作封面。
3. 在「我的」退出，使用「本地演示 · 买家」进入同一车行。查看新发布车辆，填写联系人、手填电话和未来的到店时间。提交后保存预约编号。
4. 电脑后台刷新「看车预约」，确认后登记到店。买家刷新「我的预约」可见同一笔预约的最新状态。切换到远山车行账号可验证两店数据隔离。
5. 下架该车后，店铺列表移除车辆，已分享的详情显示下架状态，已有预约保留。

本地演示提供两个固定的模拟微信用户，便于切换角色。重新登录同一演示身份会恢复该身份的员工绑定和预约。两台手机实际转发卡片、真实扫码和微信手机号授权在体验版验证。

### 同一 Wi-Fi 下的真机调试

先按上文启动本机 Demo，将手机和 Mac 连到同一个可信 Wi-Fi，在仓库根目录运行：

```sh
./devlops/debug-device.sh
```

脚本读取 Mac 无线网卡的 IPv4 地址，同时为 Docker 发布应用端口，并将该地址编译进小程序的 API、图片与上传请求。已在开发者工具设置的 AppID 和个人项目配置会保留。更换 Wi-Fi 或 IP 后重新运行；无线网卡不是 `en0` 时可指定 `LAN_INTERFACE=en1`，也可通过 `LAN_IP` 指定 Mac 的局域网 IPv4。

先用手机浏览器打开脚本输出的健康检查地址，看到 `{"ok":true}` 后，在微信开发者工具重新编译 `miniapp/dist/build/mp-weixin`，点「真机调试」扫码。使用具备开发权限的 AppID；调试本地 HTTP 时可在项目本地设置中勾选「不校验合法域名」。手机浏览器也打不开时，先检查同一网段、访客网络隔离和 Mac 防火墙。手机上如有微信本地网络权限提示，允许访问。

局域网调试期间，同网设备可访问本项目的演示后台。结束后运行 `docker compose -f devlops/docker-compose.yml up -d --no-build app` 恢复仅本机访问。公网体验版按下一节配置 HTTPS。

## 微信体验版

1. 准备小程序 AppID、AppSecret、HTTPS 服务地址和体验成员。将 HTTPS 入口反向代理至应用，配置小程序的 request、uploadFile 和 downloadFile 合法域名。车辆图片与 API 同域。
2. 使用独立的体验库和照片卷。首次启动前在服务环境设置 `APP_ENV=trial`、`WX_APP_ID`、`WX_APP_SECRET`、`WX_ENV_VERSION=trial`、`SEED_ADMIN_PASSWORD`，并设置独立的 `MYSQL_PASSWORD` 和 `MYSQL_ROOT_PASSWORD`。管理员初始密码至少 12 位，在首次初始化库时写入。用 `docker compose -p g6r-trial -f devlops/docker-compose.yml up -d` 启动体验项目。与本机 Demo 并行运行时，设置独立的主机端口（例如 `APP_PORT=8081`）。
3. 后端凭据仅存放在服务环境。小程序构建只需公开 AppID 和 HTTPS 地址。导出这两个变量并构建：

```sh
export WX_APP_ID=wx替换为实际的AppID
export VITE_API_ORIGIN=https://替换为你的服务域名
docker run --rm -e WX_APP_ID -e VITE_API_ORIGIN -v "$PWD/miniapp:/work" -w /work node:18.20.8 sh -c 'npm ci && npm run build:mp-weixin'
```

4. 导入编译产物、上传并设为体验版。在小程序后台完成隐私保护指引配置，并确认手机号能力已开通。授权失败或买家拒绝时，表单支持手填电话。体验环境关闭模拟登录。
5. 用两部加入体验名单的手机验证，车商绑定后在手机发布并分享，买家扫码或打开分享卡片，微信登录、授权手机号并预约。回到电脑确认订单，再回买家手机检查预约状态。店铺码由 Go 服务向微信获取，scene 携带店铺标识。

## 工程与数据

| 目录 | 用途 |
| --- | --- |
| `cmd/server`、`configs` | 启动、停机与配置 |
| `internal/app` | Gin 路由组、鉴权中间件、身份与店铺权限、车源、预约 |
| `internal/storage`、`migrations` | GORM 模型、连接池、种子数据、嵌入式版本化 MySQL 迁移 |
| `internal/wechat` | 登录换取 openid、手机号授权、店铺码 |
| `web`、`miniapp` | 电脑后台、微信小程序 |
| `assets/demo`、`devlops` | 本地样车配图与部署入口 |

登录使用 AppID 与 openid 识别用户，应用会话和绑定码在库中保存摘要。店铺是公开入口，商家权限通过成员关系校验。买家预约按车行和用户查询，预约与车辆之间具有复合外键。同一预约提交标识可安全重试。每次新预约与上下架操作在事务内锁定相应车辆。

## 开发与测试

```sh
go test ./...
go vet ./...
```

集成测试需要 MySQL 8 的独立空测试库，库名以 `_test` 结尾。测试会创建两家车行和验收数据，避免使用业务库。可按以下方式临时运行：

```sh
docker run -d --rm --name g6r-test-db --tmpfs /var/lib/mysql \
  -p 127.0.0.1:13316:3306 -e MYSQL_DATABASE=garage_test \
  -e MYSQL_USER=garage -e MYSQL_PASSWORD=garage_fixture \
  -e MYSQL_ROOT_PASSWORD=garage_fixture_root mysql:8.0
# 等待数据库初始化完成后运行
G6R_TEST_DSN='garage:garage_fixture@tcp(127.0.0.1:13316)/garage_test' go test -race -count=1 ./...
docker stop g6r-test-db
```

测试覆盖员工绑定与重放、跨店访问、图片上传、草稿发布、并发预约、非法状态流转和下架后的旧分享链接。微信适配器使用模拟响应检查登录码、手机号授权码和店铺码请求；真实凭据通过体验版验收。

后端遵循 [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)。仓库内的 [g6r-go-backend 技能](.agents/skills/g6r-go-backend/SKILL.md) 记录 Go 后端、多租户约定，以及 Go、Vue 和微信小程序的代码注释规范。样车图片由内置 imagegen 生成，提示为「自然光下车行场地的银色高尔夫与蓝色凯美瑞，完整前侧车身、空白车牌、无文字」，分别保存为 `assets/demo/golf.jpg` 和 `assets/demo/camry.jpg`。
