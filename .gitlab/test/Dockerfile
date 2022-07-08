FROM golang:1.16-alpine

RUN apk update

# 安装 make/sed
RUN apk add gcc g++ make libffi-dev openssl-dev libtool sed curl

# 安装MySQL https://blog.csdn.net/m0_47406832/article/details/122838982
RUN apk add --no-cache mysql mysql-client \
	&& apk add openrc --no-cache          \
	&& rc-status                          \
	&& rc-update add mariadb default      \
	&& touch /run/openrc/softlevel        \
	&& /etc/init.d/mariadb setup

RUN rc-service mariadb start                \
    && mysqladmin -u root password "123456" \
    && sed -i 's/skip-networking/port = 3306/g' /etc/my.cnf.d/mariadb-server.cnf
# RUN rc-service mariadb stop

# 安装redis https://www.codeleading.com/article/59525807635/
RUN apk add --no-cache redis   \
	&& rc-update add redis default

# 同时启动两个服务
# ENTRYPOINT ["rc-service mariadb restart && rc-service redis start"]

# 打包镜像 每次变更镜像时，将版本自增
# docker login hub.hobot.cc
# docker build --no-cache -t hub.hobot.cc/aitools/slardar_cicd:v0.1.6 .
# docker image push hub.hobot.cc/aitools/slardar_cicd:v0.1.6
