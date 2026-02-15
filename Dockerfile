# build golang backend application
FROM amd64/golang:1.23-alpine AS backend
WORKDIR /app
COPY src/backend .
ENV CGO_ENABLED=0 GOARCH=amd64 GOOS=linux GOFLAGS=-mod=vendor
RUN go build -ldflags "-s -w" -o ./build/inventory_control ./main.go

# build vue frontend static files
FROM amd64/node:20-alpine AS frontend
ENV PNPM_HOME="/pnpm" PATH+=":$PNPM_HOME"
RUN corepack enable && corepack use pnpm@latest
WORKDIR /app
COPY src/frontend/package.json src/frontend/pnpm-lock.yaml ./
RUN --mount=type=cache,id=pnpm,target=/pnpm/store pnpm install --frozen-lockfile
COPY src/frontend/vite.config.ts src/frontend/tsconfig.json src/frontend/index.html ./
COPY src/frontend/public public
COPY src/frontend/src src
RUN pnpm build

# final stage, full build application
FROM amd64/alpine:latest
RUN apk add tzdata && cp /usr/share/zoneinfo/Europe/Moscow /etc/localtime && echo "Europe/Moscow" >/etc/timezone && apk del tzdata
COPY --from=frontend app/dist /www/data/static
COPY --from=backend app/build/inventory_control /usr/bin/inventory_control
ENTRYPOINT [ "inventory_control" ]
