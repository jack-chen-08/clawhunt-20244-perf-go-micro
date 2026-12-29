# Dockerfile · rulechk 交付包复跑镜像（Go 1.22 单阶段 · 无第三方依赖 · 可离线）
FROM golang:1.22-slim

ENV CGO_ENABLED=0 \
    GOFLAGS=-mod=mod \
    GOCACHE=/tmp/gocache \
    REPORT_DIR=/srv/out

WORKDIR /srv

# 无第三方依赖，不需要 go mod download；只拷代码
COPY . .

RUN mkdir -p /srv/out && chmod 777 /srv/out && chmod -R a+rX /srv

# 复跑入口：把 04_verifier 的测试注入参考解副本跑一遍，日志落 /srv/out
CMD ["bash", "scripts/docker_verify.sh"]
