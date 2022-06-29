#!/usr/bin/env bash

# This is a tools shell script
# used by Makefile commands

set -o errexit
set -o nounset
set -o pipefail

GO111MODULE=on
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
    packages=$(awk '{s1="'$SLARDAR_DIR'"; s2="/"; print s1 s2 $1}' test/packages.txt)

    # TODO 支持并发测试
    # 所有要跑单测的目录都会输出覆盖率到 coverage.out 文件中
    go test -gcflags=-l -p 1 -coverprofile coverage.out $packages

    # 输出覆盖率
    # go tool cover -html=coverage.out -o coverage.html
    # go tool cover -func=coverage.out
}


function test_coverage() {
    echo "running go test and upload coverage report..."
    packages=$(awk '{s1="'$SLARDAR_DIR'"; s2="/"; print s1 s2 $1}' test/packages.txt)

    # TODO 支持并发测试
    # 所有要跑单测的目录都会输出覆盖率到 coverage.out 文件中
    go test -gcflags=-l -p 1 -coverprofile coverage.out $packages

    # 输出覆盖率
    # go tool cover -html=coverage.out -o coverage.html
    go tool cover -func=coverage.out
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