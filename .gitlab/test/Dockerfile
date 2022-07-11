FROM golang:1.16-alpine

ENV GOPROXY="https://goproxy.cn,direct"
ENV GO111MODULE=on

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
	&& apk add --no-cache gcc g++ make libffi-dev openssl-dev libtool sed curl git

