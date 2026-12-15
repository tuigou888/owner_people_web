FROM golang:1.26-alpine AS build
WORKDIR /src
# 国内服务器访问 proxy.golang.org 常超时，默认走国内代理；需要时可用 --build-arg 覆盖
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=$GOPROXY
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/blog-api ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /out/blog-api /usr/local/bin/blog-api
EXPOSE 8080
ENTRYPOINT ["blog-api"]
