# Fox-Panel

轻量、自托管的**网站导航 + 网页收藏面板**。单二进制、零外部依赖，默认 SQLite，部署即用。
在 [AnGe-Panel](https://github.com/liandu2024/AnGe-Panel) / Sun-Panel 基础上持续自研的个人工作台版本。

当前版本 **v1.2.16** · 完整变更见 [CHANGELOG.md](./CHANGELOG.md)

---

## 功能

### 导航与收藏

- **双模式**：网站导航（小图标宫格 / 详情卡片）+ 网页收藏（文章、教程单页收藏，可置顶）
- **分组与二级文件夹（一层）**：分组下可建文件夹，首页显示为 2×2 拼图磁贴，点击弹层显示文件夹内站点
  - 文件夹与站点**统一网格混排**：长按 350ms 后可把文件夹拖到任意站点之间，也可把站点拖到任意位置或跨分组移动
  - 站点拖到站点/文件夹上**悬停约 0.55 秒**（虚线高亮）松手：叠到站点上自动以对方标题新建文件夹并放入两者；叠到文件夹磁贴上则把站点移入该文件夹
  - 文件夹支持**双击 / 悬停铅笔就地改名**；拖出顺序、删除文件夹（站点自动回退到分组）均在「设置 → 文件夹」中管理
- **分组批量操作**：分组标题悬停「多选」进入多选态，支持 `Shift` 区间选择、`Ctrl/Cmd+A` 全选、`Esc` 退出；工具栏可**批量修改、批量移动、批量合并为附加链接、批量删除（3 秒倒计时防误删）、批量移入文件夹**
- **多链接与线路切换**：一个站点可挂多条链接（内网 / 异地 / 备用镜像），顶栏一键全局切换并记忆状态
- **我常用**：首页顶部展示最近访问的站点（最多 12 个），点击自动记录次数与时间并重排；`Ctrl/Cmd+点击` 与键盘打开同样计入
- **一键场景**：把一组常用站点编成场景（运维巡检、开播、发稿…），首页卡片一键全部打开；不需要时可在「设置 → 一键场景」关闭首页展示
- **访问统计与冷门清理**：近 14 天访问趋势、访问排行、分组分布，以及 30 / 60 / 90 / 180 天未访问站点列表，可勾选一键删除冷门站点
- **站点存活探测**：默认每 15 分钟（5 秒超时、并发 8）探测站点可用性，首页图标右上角展示在线 / 离线状态点；设置页可改间隔、立即探测、查看离线清单
- **图标体系**：站点图标自动探测、在线检索、Iconify 服务端聚合缓存、本地上传 / 外链、文字图标；在线图标自动落盘复用
- **图标编辑器**：缩放、像素微调、背景色；**提取主色**（忽略透明与极暗 / 极亮像素，仅改底色不改缩放）与**屏幕吸管**（浏览器 EyeDropper）
- **外观高自由度**：亮 / 暗 / 跟随系统三态，壁纸模糊与遮罩独立可调，全局圆角、控件透明度、8 项排版参数可调，「纯净画布」模式，内置凤竹茶舍主题
  - **分组标题自定义颜色**：为每个分组单独配置亮色 / 暗色主题标题颜色，首页行内调色或「设置 → 分组管理」统一色板选择
  - **全局毛玻璃化**：统一开关（`0–40px` 模糊度）控制顶栏浮条、搜索栏、页签胶囊、悬浮菜单与登录页卡片；顶栏浮条支持开关、背景透明度与上下边距独立调节
- **素材管理**：图标与壁纸分栏管理，按引用状态筛选，使用中的素材锁定防误删
- **内置音乐播放器**：读取数据目录 `music/`，面板右上角迷你播放
- **多语言**：简体中文 / 繁體中文 / English，切换即时生效
- **公开访客空间**：分组可标记公开 / 私密，未登录访客仅能浏览公开内容

### 自动化与开放能力

- **个人 API Key 与开放接口**：设置页创建 API Key（明文只显示一次，库中仅存 SHA-256 哈希），权限范围 `read / write / backup`；开放接口可用于让 AI 助手、脚本或定时任务管理书签（见下文「开放接口」）
- **自动备份与远端同步**：每天定时把完整备份 ZIP 写入 `<数据目录>/backups`（保留 N 份），支持立即备份、下载、删除；可配置另一台 Fox-Panel 地址 + backup 权限 API Key，备份完成后自动覆盖同步过去
- **备份与迁移**：设置页导出完整 ZIP（图标、壁纸、分组、外观），导入支持追加 / 覆盖与单事务回滚；支持导入浏览器收藏夹 HTML

### 安全基线

- bcrypt 密码哈希；登录失败限流（IP + 账号双维度，并新增纯 IP 计数与 IPv6 `/64` 聚合，淘汰时不会驱逐仍在锁定窗口内的记录）
- SVG 净化、SSRF 内网防护、CSP / COOP / CORP / X-Frame-Options 等安全响应头
- 开放接口 Bearer 鉴权 + 权限范围控制，禁用 Key 立即失效

## 快速开始

两种形态，任选一种：**Linux 原生二进制（systemd）** 或 **Docker**。数据目录格式一致，可互相迁移。

### Linux 原生部署（systemd，推荐）

从 [Releases](../../releases) 下载发行包 `fox-panel-<版本>-linux-amd64.tar.gz`（或 `arm64`），内含静态二进制、种子数据与安装脚本：

```bash
tar xzf fox-panel-1.2.16-linux-amd64.tar.gz
cd fox-panel-1.2.16-linux-amd64
sudo sh deploy/install.sh            # 默认装到 /opt/fox-panel，用户 foxpanel，监听 127.0.0.1:3005
```

脚本会：建系统用户与目录 → 放二进制 → 首次初始化种子库（已有数据不覆盖）→ 写 `/etc/systemd/system/fox-panel.service` 并开机自启 → 本机自测。

常用选项：`--dir /opt/fox-panel`、`--user www`、`--host 0.0.0.0`、`--port 3005`、`--trusted-proxies 127.0.0.1,::1`。

**反代与 HTTPS**：照 `deploy/nginx.example.conf` 修改域名和证书路径，证书用 acme.sh / certbot 独立签发。反代后面务必确认 `conf/conf.ini` 的 `[base] trusted_proxies` 已配置（install.sh 默认写入 `127.0.0.1,::1`）。

**升级**：替换二进制重启即可（约 1 秒，数据不动）

```bash
systemctl stop fox-panel
install -m 0755 fox-panel.new /opt/fox-panel/fox-panel
systemctl start fox-panel
```

**日志**：`journalctl -u fox-panel -f`（`-log-file=false` 只走系统日志）
**卸载**：`systemctl disable --now fox-panel; rm /etc/systemd/system/fox-panel.service; systemctl daemon-reload`（数据目录自行决定留删）

自行打包：`sh scripts/package-linux.sh amd64`（需要 Go 1.22+ 与 Node 22+；已有二进制可加 `--bin 路径` 跳过编译）。

### Docker Compose

```yaml
services:
  fox-panel:
    image: fox-panel:1.2.16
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

从 [Releases](../../releases) 下载归档后：

- **NAS 图形界面**：Docker → 镜像 → 添加镜像 → 选择导入镜像 → 选中未压缩的 `.tar`
- **命令行**：`docker load -i fox-panel-1.2.16-image.tar`

### 从源码构建

```bash
docker build -t fox-panel:1.2.16 .
```

交叉编译与服务器上手工编译见 [docs/维护手册.md](./docs/维护手册.md)。

## 首次登录

访问 `http://<IP>:3005`，默认账号 `admin`、密码 `admin`。**登录后第一件事：进「我的信息」修改密码。**

## 使用指南（v1.2.6+ 新增功能）

### 二级文件夹

| 操作 | 位置 |
|---|---|
| 新建文件夹 | 首页多选站点后点工具栏「移入文件夹」输入名称；或「设置 → 文件夹」按分组新建 |
| 拖站点进入文件夹 | 长按 350ms 拖起站点，悬停到文件夹磁贴约 0.55 秒（虚线高亮）松手 |
| 两站叠成文件夹 | 长按拖起站点，悬停到另一个站点约 0.55 秒（虚线高亮）松手，以对方标题新建文件夹并放入两者 |
| 拖拽排序 | 同一网格内任意拖动文件夹 / 站点调整位置；支持跨分组拖站点（文件夹不可跨组） |
| 改名 | 首页双击文件夹磁贴或悬停点右上角铅笔；也可在「设置 → 文件夹」 |
| 移出文件夹 | 打开文件夹弹层：长按拖起站点拖到弹层外（可落到首页任意分组网格指定位置）松手；或点站点右上角「移出」按钮回本组根级；也可在「设置 → 文件夹」批量管理 |
| 删除文件夹 | 「设置 → 文件夹」删除（站点自动回到分组，不会删除站点） |

> 提示：拖动需要先**长按约 0.35 秒**再移动；快速拖到文件夹位置只调整顺序，不改变归属。

### 一键场景

- 管理：「设置 → 一键场景」，选择站点保存为场景，可隐藏 / 显示首页场景卡片
- 使用：首页顶部场景卡片点击后批量新标签打开（浏览器首次会询问是否允许弹窗）

### 站点存活探测

- 「设置 → 存活探测」：开关、探测间隔（1–1440 分钟，默认 15）、超时（1–15 秒，默认 5）、立即探测、离线清单
- 结果写入站点 `probe_status / probe_latency_ms / probe_checked_at`，首页图标右上角绿 / 红点（悬停显示延迟）

### 访问统计

- 「设置 → 访问统计」：站点总数、累计访问、近 14 天趋势、访问排行、分组分布、冷门站点清理
- 数据来源：`item_icon.click_count / last_click_at` 与访问流水表 `item_visit`

### 自动备份与远端同步

- 「设置 → 自动备份」：每日定时（整点，默认 03:00）、本地保留份数（默认 7）、立即备份、下载 / 删除
- 远端同步：填写另一台 Fox-Panel 地址与该面板创建的 `backup` 权限 API Key，备份后通过 `/api/open/backup/import` 覆盖同步（**会用本机数据覆盖远端账号数据，请谨慎开启**）

## 开放接口（个人 API Key）

在「设置 → API Key」创建 Key（`fpk_` 开头，仅创建时显示一次），请求头携带：

```
Authorization: Bearer fpk_xxxxxxxx
```

| 方法 | 路径 | 权限 | 说明 |
|---|---|---|---|
| GET | `/api/open/manifest` | 任意有效 Key | 能力清单与给 AI 助手的使用说明 |
| GET | `/api/open/groups?groupType=website` | read | 分组列表 |
| GET | `/api/open/items?groupType=website&keyword=` | read | 站点列表（含 `folderId`、点击统计、探测状态） |
| GET | `/api/open/scenes` | read | 一键场景列表 |
| GET | `/api/open/stats?staleDays=90` | read | 访问统计概览 |
| POST | `/api/open/items` | write | 新增站点（`groupId`、`title`、`url`、`description`） |
| POST | `/api/open/items/update` | write | 修改站点（`id` 及要改的字段） |
| POST | `/api/open/items/delete` | write | 批量删除站点（`ids`） |
| GET | `/api/open/backup/export` | backup | 导出完整备份 ZIP |
| POST | `/api/open/backup/import` | backup | 覆盖导入备份 |

登录态内部接口（前端使用，均需登录 token 头）：`/api/panel/folder/{save,delete,moveItems,sort}`、`/api/panel/group/sortEntries`、`/api/panel/scene/{list,save,delete,setVisible}`、`/api/panel/probe/{get,set,run,offline}`、`/api/panel/stats/overview`、`/api/panel/apiKey/{list,create,delete,toggle}`、`/api/panel/backupJob/{get,setConfig,run,download,delete}`、`/api/panel/itemIcon/{batchMove,batchEdit,batchMerge,reportVisit}`。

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

所有状态集中在数据目录（容器内 `/data`，原生部署为 `<安装目录>/data`）：

```
data/
├── conf/       运行配置
├── database/   SQLite 数据库（账号、分组、文件夹、站点、访问统计、场景、API Key、外观）
├── uploads/    上传的图标与壁纸
├── backups/    自动备份 ZIP（启用自动备份后生成）
├── music/      音乐播放器的音频文件
└── runtime/    临时文件
```

备份 = 打包整个数据目录，或对存储卷打快照；也可在「设置 → 导出 / 导入」生成 / 恢复 ZIP。换机器整目录拷贝即可迁移。

> 说明：ZIP 备份/导入 JSON 暂不包含文件夹结构（`item_icon_folder` 与 `folder_id`），恢复后文件夹内站点会回到分组根级；SQLite 文件本身完整包含全部数据。

## 版本与升级

版本线独立管理，从 `v1.0.0` 起，当前 `v1.2.16`。版本号单一来源是 `package.json`（构建时自动同步到 `assets/version` 与 `.env`）。每个版本的变更记录见 [CHANGELOG.md](./CHANGELOG.md)，升级与回滚方式、服务器编译与 Docker 镜像发布流程见 [docs/维护手册.md](./docs/维护手册.md)，部署细节见 [docs/部署说明.md](./docs/部署说明.md)。

## 目录结构

```
main.go            入口，内嵌 dist 前端资源
api/               HTTP 接口（gin）：panel / system / open
router/            路由与中间件（登录、公开访问、API Key 拦截）
background/        后台任务：站点存活探测、自动备份调度
initialize/        启动引导、参数解析、数据库初始化与迁移
models/            GORM 模型
lib/               配置、缓存、队列、日志、系统设置缓存等基础库
lang/              后端语言文件
src/               前端源码（Vue 3 + TypeScript + Naive UI + Tailwind）
public/            静态资源（favicon 等）
seed/              首次启动的种子数据与预置壁纸
deploy/            原生部署：install.sh / fox-panel.service / nginx.example.conf
scripts/           构建与打包：build.sh / build.ps1 / package-linux.sh
docker/            容器入口脚本（Dockerfile / entrypoint）
docs/              维护手册与部署说明
```

## 致谢与许可

- 本仓库基于 [AnGe-Panel](https://github.com/liandu2024/AnGe-Panel) / [Sun-Panel](https://github.com/hslr-s/sun-panel) 早期开源源码持续自研；本仓库为独立维护版本，与上游无隶属关系。
- MIT License，全文见 [LICENSE](./LICENSE)。
- 界面图标部分来自 [igoutu.cn](https://igoutu.cn/icons)；预置壁纸为自用素材，若对外分发请替换为自有或已授权素材。
