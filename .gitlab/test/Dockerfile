FROM art-internal.hobot.cc/library/golang:1.18-alpine

ENV GOPROXY="https://goproxy.cn,direct"
ENV GO111MODULE=on

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
	&& apk add --no-cache gcc g++ make libffi-dev openssl-dev libtool sed curl git

# docker login hub.hobot.cc
# docker build --no-cache -t hub.hobot.cc/builder/slardar_cicd:v0.2.1 .
# docker image push hub.hobot.cc/builder/slardar_cicd:v0.2.1
