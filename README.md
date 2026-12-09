# Fox-Panel

轻量、自托管的网站导航与网页收藏面板。单二进制、零外部依赖，默认 SQLite，部署即用。

当前版本 **v1.0.0**。

---

## 功能

- **双模式**：网站导航（小图标宫格 / 详情卡片）+ 网页收藏（文章、教程单页收藏，可置顶）
- **多链接与线路切换**：一个站点可挂多条链接（内网 / 异地 / 备用镜像），顶栏一键全局切换并记忆状态
- **五源图标体系**：站点图标自动探测、在线检索、Iconify 服务端聚合缓存、本地上传 / 外链、文字图标；在线图标自动落盘复用
- **外观高自由度**：亮 / 暗 / 跟随系统三态，壁纸模糊与遮罩独立可调，全局圆角、控件透明度、8 项排版参数可调，「纯净画布」模式
- **素材管理**：图标与壁纸分栏管理，按引用状态筛选，使用中的素材锁定防误删
- **多语言**：简体中文 / 繁體中文 / English，切换即时生效
- **公开访客空间**：分组可标记公开 / 私密，未登录访客仅能浏览公开内容
- **备份与迁移**：完整 ZIP 导出（图标、壁纸、分组、外观），导入支持追加 / 覆盖双模式与单事务回滚；支持导入浏览器收藏夹 HTML
- **安全基线**：bcrypt 密码哈希、IP + 账号双维度防爆破限流、SVG 净化、SSRF 内网防护、CSP / COOP / CORP / X-Frame-Options 等响应头

## 安装

### Docker Compose（推荐）

```yaml
services:
  fox-panel:
    image: fox-panel:1.0.0
    container_name: fox-panel
    restart: unless-stopped
    ports:
      - "3005:3005"
    volumes:
      - ./data:/data
    environment:
      - TZ=Asia/Shanghai
    command: ["/app/fox-panel", "-log-file=false"]
```

```bash
docker compose up -d
docker logs -f fox-panel
```

### 离线镜像导入

从 [Releases](../../releases) 下载镜像归档后：

- **NAS 图形界面**：Docker → 镜像 → 添加镜像 → 选择导入镜像 → 选中 `.tar`（图形界面只认未压缩的 `.tar`）
- **命令行**：

```bash
docker load -i fox-panel-1.0.0-image.tar
```

### 从源码构建

```bash
docker build -t fox-panel:1.0.0 .
```

本机交叉编译（不需要在服务器装 Go / Node）见 [docs/维护手册.md](./docs/维护手册.md)。

## 首次登录

访问 `http://<IP>:3005`，账号 `admin`、密码 `admin`。

**登录后第一件事：进「我的信息」改密码。**

## 配置

运行配置位于数据目录的 `conf/conf.ini`，首次启动自动生成。常用项：

| 项 | 说明 | 默认 |
|---|---|---|
| `[base] http_port` | 监听端口 | `3005` |
| `[base] http_host` | 绑定地址 | 空（全部网卡） |
| `[base] database_drive` | `sqlite` / `mysql` | `sqlite` |
| `[base] cache_drive` | `memory` / `redis` | `memory` |
| `[base] trusted_proxies` | 反代信任的 IP / CIDR，**放在反代后面必须配** | 空 |
| `[sqlite] file_path` | SQLite 文件路径 | `./database/database.db` |

环境变量（优先级低于命令行参数）：

| 变量 | 说明 |
|---|---|
| `ANGE_PORT` | 监听端口 |
| `ANGE_HOST` | 绑定地址 |
| `ANGE_DATA_DIR` | 数据根目录 |
| `ANGE_WEB_DIR` | 外部前端目录（覆盖内嵌资源） |

## 数据与备份

所有状态集中在数据目录（容器内 `/data`）：

```
data/
├── conf/       运行配置
├── database/   SQLite 数据库（账号、分组、站点、外观）
├── uploads/    上传的图标与壁纸
└── runtime/    临时文件
```

备份 = 打包这个目录，或对存储卷打快照。换机器只需整目录拷过去。

## 版本与升级

版本线独立管理，从 `v1.0.0` 起。升级与回滚方式见 [docs/维护手册.md](./docs/维护手册.md)。

## 目录结构

```
main.go            入口，内嵌 dist 前端资源
api/               HTTP 接口（gin）
router/            路由与中间件
initialize/        启动引导、参数解析、数据库初始化
models/            GORM 模型
lib/               配置、缓存、队列、日志、语言等基础库
lang/              后端语言文件
src/               前端源码（Vue 3 + TypeScript + Naive UI + Tailwind）
public/            静态资源（favicon 等）
seed/              首次启动的种子数据与预置壁纸
docker/            容器入口脚本
docs/              维护手册与部署说明
```

## 许可

MIT License，全文见 [LICENSE](./LICENSE)。

界面图标部分来自 [igoutu.cn](https://igoutu.cn/icons)；预置壁纸为自用素材，若对外分发请替换为自有或已授权素材。
