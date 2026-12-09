# Fox-Panel 多阶段构建：前端 → 后端 → 运行镜像
# 用法：docker build -t fox-panel:2.45 .
# 国内网络可前置：docker build --build-arg NPM_REGISTRY=https://registry.npmmirror.com .

# ---------- 1. 构建前端 ----------
FROM node:22-alpine AS web

ARG NPM_REGISTRY=https://registry.npmjs.org
WORKDIR /web

COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund --registry=${NPM_REGISTRY}

COPY index.html vite.config.ts tsconfig.json postcss.config.js tailwind.config.js ./
COPY .env add-frontend-version.js ./
COPY src ./src
COPY public ./public
COPY config ./config

RUN npm run build-only


# ---------- 2. 构建后端（纯 Go SQLite 驱动，CGO_ENABLED=0 静态构建）----------
FROM golang:1.23-alpine AS server

ARG GOPROXY=https://goproxy.cn,direct
WORKDIR /build

COPY go.mod go.sum main.go ./
COPY api ./api
COPY assets ./assets
COPY conf ./conf
COPY global ./global
COPY initialize ./initialize
COPY lang ./lang
COPY lib ./lib
COPY models ./models
COPY router ./router
COPY structs ./structs
COPY --from=web /web/dist ./dist

RUN go env -w GO111MODULE=on GOPROXY=${GOPROXY} \
 && CGO_ENABLED=0 go build -trimpath -o fox-panel \
      -ldflags="-s -w -X sun-panel/global.RUNCODE=release -X sun-panel/global.ISDOCKER=docker" \
      ./main.go


# ---------- 3. 运行镜像 ----------
FROM alpine:3.21

LABEL org.opencontainers.image.title="Fox-Panel" \
      org.opencontainers.image.description="Fox-Panel — self-hosted navigation and bookmarks panel" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="1.0.2"

RUN apk add --no-cache bash ca-certificates tzdata su-exec

WORKDIR /app

# 前端产物（存在时优先于二进制内嵌资源）
COPY --from=web /web/dist /app/web

# 静态单二进制
COPY --from=server /build/fox-panel /app/fox-panel

# 首次启动种子数据
COPY seed /app/seed

COPY docker/entrypoint.sh /entrypoint.sh
COPY LICENSE /app/LICENSE

RUN chmod +x /app/fox-panel /entrypoint.sh \
 && /app/fox-panel -config >/dev/null 2>&1 || true

RUN mkdir -p /app/defaults \
 && if [ -d /app/conf ]; then rm -rf /app/defaults/conf && mv /app/conf /app/defaults/conf; fi

EXPOSE 3005

ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/fox-panel"]
