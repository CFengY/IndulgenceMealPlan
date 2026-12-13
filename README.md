# 放纵餐计划

>go后端学习中。。。。<br>
>功能不完善，正在逐步增添新功能中。。。   
>前端完全是vibe coding   
>claude code + GLM 5.1 + UI/UX skill

## 启动流程
- 拉取仓库
  
- 进入 **frontend** 
  
- 在终端输入<br>
  
    `npm install` 安装依赖    
    `npm run dev` 运行前端应用

- 另起一个终端  
  
- 进入项目目录    
  
    `go mod tidy` 安装依赖包    
    `go run main.go` 启动后端应用

- 记得修改 **config.yaml** 文件
  
- 浏览器中输入地址 **http://localhost:3000**

## 账号密码升级

已有账号首次成功登录时会升级为 Argon2id 哈希。首次使用新版后端前请查看[密码升级与存量迁移说明](docs/password-migration.md)。

## 后端部署（Docker）

镜像目标平台为 **linux/amd64**，产物为静态编译的单个二进制，运行在 alpine 上并以非 root 用户启动。

### 构建镜像

```bash
docker build -t indulgence-meal-plan:local .
```

若网络无法直连 Docker Hub，可指定国内镜像源：

```bash
docker build \
  --build-arg GO_IMAGE=docker.1ms.run/library/golang:1.27-alpine \
  --build-arg RUNTIME_IMAGE=docker.1ms.run/library/alpine:3.20 \
  -t indulgence-meal-plan:local .
```

### 一键启动（含 MySQL / Redis）

```bash
# 首次部署才需要从模板复制（已存在真实配置时请勿覆盖）
[ -f .env ] || cp .env.example .env
[ -f deploy/config-myself.yaml ] || cp deploy/config-myself.example.yaml deploy/config-myself.yaml
# 编辑上面两个文件，填入 MySQL 密码与 AI Key，然后：
docker compose up -d
docker compose logs -f app
```

访问 `http://localhost:8080`。

| 说明 | 位置 |
| --- | --- |
| 容器配置（挂载进镜像，不进镜像层） | `deploy/config-myself.yaml` |
| MySQL 密码（需与上面配置中 `mysql.password` 一致） | `.env` |
| 上传图片持久化 | 命名卷 `uploads` |
| MySQL / Redis 数据持久化 | 命名卷 `mysql-data`、`redis-data` |

- 配置文件名固定为 `config-myself.yaml`（见 `config/config.go`），容器内挂载到 `/app/config-myself.yaml`。
- 容器内 `mysql.host` / `redis.host` 必须使用 compose 服务名 `mysql` / `redis`，不能写 `127.0.0.1`。
- 日志默认输出到 stdout，用 `docker logs` 查看；如需落盘可改 `log.output: file` 并挂载卷。
- 上传的图片以 `/images` 路径对外提供。

### 部署到 x86_64 服务器

```bash
# 本机导出
docker save indulgence-meal-plan:local | gzip > indulgence-meal-plan-amd64.tar.gz
# 服务器导入
gunzip -c indulgence-meal-plan-amd64.tar.gz | docker load
```

## 前端部署

前端与后端**同源**部署，浏览器不触发跨域，后端 `middleware/cors.go` 的来源白名单无需修改。
支持两种拓扑：

| 拓扑 | 适用场景 | nginx 配置 |
| --- | --- | --- |
| A. 独立部署 | 这台机器只有本项目 | [deploy/nginx.conf](deploy/nginx.conf)，compose 自带 nginx 容器 |
| B. 挂在全局 nginx 后面 | 一台 nginx 代理多个项目，按路径前缀区分 | [deploy/nginx-prefix.conf](deploy/nginx-prefix.conf) |

### 拓扑 A：独立部署（根路径）

```bash
cd frontend && npm run build          # 默认就是根路径构建
tar -czf dist.tar.gz -C dist .
```

```text
浏览器 ──:80──> nginx 容器 ──┬── /          静态文件（挂载 frontend/dist）
                             ├── /api/      ──> meal_server:8080
                             └── /images/   ──> meal_server:8080
```

服务器上把产物解压到 `frontend/dist`（**只需构建产物，不需要前端源码**），然后：

```bash
mkdir -p frontend/dist
tar -xzf dist.tar.gz -C frontend/dist
docker compose --profile standalone up -d     # 注意 standalone profile
```

产物放在别处时，在 `.env` 里改 `WEB_ROOT=/你的路径`。

### 拓扑 B：挂在全局 nginx 后面（路径前缀）

全局 nginx 按前缀区分项目时，本项目用 `/meal/` 前缀。这时前端**必须按子路径构建**，
否则产物里写死的 `/assets/...`、`/images/...` 会打到域名根下，和其他项目抢命名空间。

```bash
cd frontend
VITE_BASE_PATH=/meal/ npm run build   # 注意结尾斜杠
tar -czf dist.tar.gz -C dist .
```

```text
浏览器 ──> 全局 nginx ──┬── /meal/        静态文件（alias 读磁盘）
                        ├── /meal/api/    ──> meal_server:8080/api/
                        └── /meal/images/ ──> meal_server:8080/images/
```

#### 1. 让全局 nginx 能解析到后端

后端容器在共享网络上的名字是 `meal_server`（compose 服务名），全局 nginx 用
`http://meal_server:8080` 访问。需要一张两边都接入的 Docker 网络：

```bash
docker network create web          # 若已有共享网络，改 .env 里的 GATEWAY_NETWORK
docker compose up -d               # 不要加 standalone，本项目不需要自带 nginx
```

`mysql` / `redis` 只在项目内部网络上，不会暴露到这张共享网络。

#### 2. 前端产物放到宿主机目录

```bash
mkdir -p /srv/meal/web
tar -xzf dist.tar.gz -C /srv/meal/web
```

#### 3. 把 location 段粘进全局 nginx

[deploy/nginx-prefix.conf](deploy/nginx-prefix.conf) 里的内容粘进全局 nginx 已有的
`server` 块。

前缀名可以改（比如 `/diet/`），但要同时改 `VITE_BASE_PATH` 和配置里的 `/meal/`，
两处必须一致。

```bash
nginx -t && nginx -s reload
```

**换前缀或换域名时要重新构建前端** —— 前缀是构建时写进产物的，不是运行时可配的。

### 关于 `VITE_API_BASE_URL` 与 `VITE_BASE_PATH`

- `VITE_API_BASE_URL`：**保持为空**。接口地址默认跟随部署路径推导：
  根路径部署得到 `/api/v1/...`，子路径部署得到 `/meal/api/v1/...`。
  代码见 [frontend/src/utils/base.ts](frontend/src/utils/base.ts)。
- `VITE_BASE_PATH`：仅子路径部署时设置，默认 `/`。改它必须重新 build。
- 本地 `npm run dev` 始终按根路径运行（`vite.config.ts` 里的 proxy 转发到 `localhost:8080`），
  不受上面两项影响。

### 3. 启动

```bash
docker compose up -d
docker compose ps          # imp-nginx 应为 Up 且 0.0.0.0:80->80
```

访问 `http://<服务器地址>` 即可。前端 `.env` 里的 `VITE_API_BASE_URL` **保持为空**，
无需改动（详见下一节）。

### 4. nginx 配置要点

[deploy/nginx.conf](deploy/nginx.conf) 已挂载到容器的 `/etc/nginx/conf.d/default.conf`，
四个关键点：

| 指令 | 为什么必须 |
| --- | --- |
| `try_files $uri $uri/ /index.html` | 前端用 react-router，刷新 `/meals` 这类子路由需要回退到 index.html，否则 404 |
| `proxy_buffering off`（`/api/` 段） | AI 对话是 SSE 流式接口，开着缓冲会攒完整段才一次性返回，表现为「卡住不动然后突然全出」 |
| `client_max_body_size 12m` | nginx 默认 1MB，而上传图片上限是 10MB，不改的话传大图直接被 nginx 挡掉 |
| `resolver 127.0.0.11` + `set $backend app:8080` | nginx 默认只在启动时解析一次服务名并缓存 IP。后端容器重新部署后 IP 会变，不重新解析就会持续 502，必须重启 nginx 才恢复 |

改动配置后：

```bash
docker compose restart nginx
```

### 5. 关于 `VITE_API_BASE_URL`

前端请求默认走**相对路径**（`/api/v1/...`），因此一份构建产物可用于任意域名、IP 和 HTTPS：

- 本地 `npm run dev`：由 `vite.config.ts` 里的 proxy 转发到 `localhost:8080`
- 线上：由 nginx 转发到后端

如需直连某个后端，把 `frontend/.env` 里的 `VITE_API_BASE_URL` 填成该地址后重新 build。
注意**不能填 `/`** —— `chat.ts`、`meal.ts` 是字符串拼接，会拼出 `//api/...`，
被浏览器当成协议相对 URL（把 `api` 当主机名）。

## 运行界面展示

![alt text](./readme.image/login.png)

![alt text](./readme.image/mainpage.png)

![alt text](./readme.image/allmeals.png)

![alt text](./readme.image/addpage.png)

![alt text](./readme.image/rangeSearch.png)

![alt text](./readme.image/alldays.png)

## AI助手

![alt text](./readme.image/助手.png)

![alt text](./readme.image/功能1.png)

## 健康目标与营养预算

登录后先进入“营养目标”填写性别、年龄、身高、体重、活动水平和目标（减脂/维持/增肌）。系统使用 Mifflin–St Jeor 公式与活动系数估算每日热量、蛋白质、脂肪和碳水预算；首页会展示当天及本周的已摄入、目标和剩余额度。

该结果用于一般饮食记录和自我管理，不构成医疗或临床营养建议。存在疾病、孕哺或特殊饮食需求时，请咨询专业人士。

## 放纵餐计划

在“放纵餐计划”中预先录入一顿计划餐的营养数据。系统会把它叠加到对应日期和自然周的真实摄入中，展示模拟后的剩余额度；计划餐不会写入真实用餐记录。
