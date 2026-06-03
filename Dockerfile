# FROM mh-acr-registry.cn-beijing.cr.aliyuncs.com/base/holo-client-c:202307201236-alpine3.18 as go

# WORKDIR /src
# COPY ./ /src
# COPY ./core/config/databases_online /src/core/config/databases.go
# COPY ./core/config/base_online /src/core/config/base.go

# ARG BUILD_PATH
# ARG GIT_USER
# ARG GIT_TOKEN

# RUN apk add --no-cache gcc binutils musl-dev libpq jemalloc git && \
#     echo "machine codeup.aliyun.com login ${GIT_USER} password ${GIT_TOKEN}" | cat > ~/.netrc && \
#     go env -w GO111MODULE=on && \
#     go env -w GOPROXY=https://goproxy.cn,direct && \
#     go env -w GOPRIVATE=codeup.aliyun.com && \
#     CGO_ENABLED=1 GOOS=linux go build -o main .${BUILD_PATH} && \
#     apk del gcc binutils musl-dev libpq jemalloc && \
#     rm -rf /var/cache/apk/*

# ###

# FROM mh-acr-registry.cn-beijing.cr.aliyuncs.com/vendor/alpine:3.18

# RUN apk update --no-cache && \
#     apk add --no-cache tzdata libpq jemalloc && \
#     cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
#     echo "Asia/Shanghai" > /etc/timezone && \
#     rm -rf /var/cache/apk/*

# WORKDIR /app
# COPY --from=go /src/main /app
# # COPY --from=go /src/core/config/databases.go /app/databases.go
# COPY --from=go /usr/local/lib/libholo-client.so /usr/local/lib/libholo-client.so
# COPY --from=go /log4c-1.2.4 /log4c-1.2.4
# COPY --from=go /src/log4crc /app/log4crc

# RUN apk add --no-cache gcc binutils musl-dev make curl && \
#     cd /log4c-1.2.4 && \
#     make install && \
#     rm -rf /log4c-1.2.4 && \
#     apk del gcc binutils musl-dev make && \
#     rm -rf /var/cache/apk/*

# CMD [ "/app/main" ]

FROM mh-acr-registry-vpc.cn-beijing.cr.aliyuncs.com/base/golang:20250401agolang1.22-holoclientc20250102 as go

WORKDIR /src
COPY ./ /src
COPY ./core/config/databases_online /src/core/config/databases.go
COPY ./core/config/base_online /src/core/config/base.go

ARG BUILD_PATH
ARG GIT_USER
ARG GIT_TOKEN

RUN yum install -y tzdata libpq jemalloc unzip git

#go env -w GOPROXY=https://mirrors.aliyun.com/goproxy && \ 镜像不成功，就注掉这个
RUN echo "machine codeup.aliyun.com login ${GIT_USER} password ${GIT_TOKEN}" | cat > ~/.netrc && \
    go env -w GO111MODULE=on && \
    go env -w GOPROXY=https://mirrors.aliyun.com/goproxy && \
    go env -w GOPRIVATE=codeup.aliyun.com && \
    CGO_ENABLED=1 GOOS=linux go build -o main .${BUILD_PATH}

FROM mh-acr-registry-vpc.cn-beijing.cr.aliyuncs.com/base/golang:20250401golang1.22-base20250102

RUN yum install -y tzdata libpq jemalloc

RUN cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app

COPY --from=go /src/main /app
COPY --from=go /usr/local/lib64/libholo-client.so /usr/local/lib64/libholo-client.so
COPY --from=go /usr/lib/liblog4c.* /usr/lib/
COPY --from=go /src/log4crc /app/log4crc
# COPY --from=go /src/data /app/data

RUN echo "/usr/local/lib64" >> /etc/ld.so.conf.d/holo.conf && \
    echo "/usr/lib" >> /etc/ld.so.conf.d/holo.conf && \
    ldconfig

CMD [ "/app/main" ]
