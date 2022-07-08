# Copyright horizon.ai

user	:=	$(shell whoami)
rev 	:= 	$(shell git rev-parse --short HEAD)

# GOBIN > GOPATH > INSTALLDIR
GOBIN	:=	$(shell echo ${GOBIN} | cut -d':' -f1)
GOPATH	:=	$(shell echo $(GOPATH) | cut -d':' -f1)
BIN		:= 	""

TEST_SHELL="./.gitlab/test/test.sh"

default: clean

clean:
	git clean -x -f -d
	@exit

test:
	@${TEST_SHELL} test
	@echo "go test finished"

test_coverage:
	@${TEST_SHELL} test_coverage
	@echo "go test with coverage finished"

.PHONY: clean test test_coverage
