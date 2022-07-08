#!/usr/bin/env bash

# This is a tools shell script
# used by Makefile commands

set -o errexit
set -o nounset
set -o pipefail

GO111MODULE=on
TEST_MARIADB=1
TEST_REDIS=1

SLARDAR_HOME=$(
	cd "$(dirname "${BASH_SOURCE[0]}")" &&
		cd ../.. &&
		pwd
)

# slardar的上级目录
SLARDAR_DIR=$(cd .. && pwd)

function test() {
    # 运行单元测试
    echo "running go test..."
    export CONF_PATH=$SLARDAR_HOME
    TEST_SEED="test/packages.txt"

    # TODO 放到Dockerfile中
    if [ $JENKINS_HOME ]; then
        echo 'init...'
        rc-service mariadb restart && rc-service redis start
        # CICD换了仓库的目录名
        TEST_SEED="pre_build.txt"
        awk '{ sub(/slardar/,"slardar_prebuild"); print $0 }' test/packages.txt > $TEST_SEED
    fi
    packages=$(awk '{s1="'$SLARDAR_DIR'"; s2="/"; print s1 s2 $1}' $TEST_SEED)

    # TODO 支持并发测试
    # 所有要跑单测的目录都会输出覆盖率到 coverage.out 文件中
    GOPROXY="https://goproxy.cn,direct" go test -race -gcflags=-l -p 1 -coverprofile coverage.out $packages
    go tool cover -func=coverage.out
}


function test_coverage() {
    echo "running go test and upload coverage report..."
    export CONF_PATH=$SLARDAR_HOME
    TEST_SEED="test/packages.txt"

    # TODO 放到Dockerfile中
    if [ $JENKINS_HOME ]; then
        echo 'init...'
        rc-service mariadb restart && rc-service redis start
        # CICD换了仓库的目录名
        TEST_SEED="pre_build.txt"
        awk '{ sub(/slardar/,"slardar_prebuild"); print $0 }' test/packages.txt > $TEST_SEED
    fi
    packages=$(awk '{s1="'$SLARDAR_DIR'"; s2="/"; print s1 s2 $1}' $TEST_SEED)
    echo $packages

    # TODO 支持并发测试
    # 所有要跑单测的目录都会输出覆盖率到 coverage.out 文件中
    # TODO: 使用共享的 Go Mod Cache
    # GPFS: /gpfs-test/cicd/build_cache/auto/data-record
    GOPROXY="https://goproxy.cn,direct" go test -race -gcflags=-l -p 1 -coverprofile coverage.out $packages

    # 输出覆盖率
    # go tool cover -html=coverage.out -o coverage.html
    cover=$(go tool cover -func=coverage.out | grep total | awk '{printf($3)}')
    echo $cover

    # 上报测试覆盖率
    # https://horizonrobotics.feishu.cn/docs/doccngNpGO2zO0C02sUaKV5gL0c#
    curl --location --request POST 'http://10.10.19.105/rec_bt_coverage/' \
      --header 'Content-Type: application/json' \
      --data-raw '{ "repo_id": "8225", "branch": "master", "coverage_rate": "$cover", "link":""}'
}


function help() {
    echo "use: test, test_coverage"
}

case $1 in
test)
	test
	;;
test_coverage)
	test_coverage
	;;
*)
	help
	;;
esac