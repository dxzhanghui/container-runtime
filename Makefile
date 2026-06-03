# Copyright (c) 2017-2021, NVIDIA CORPORATION.  All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

DOCKER ?= docker
MKDIR  ?= mkdir
DIST_DIR ?= $(CURDIR)/dist

LIB_NAME := orion-container-runtime
TOOLKIT_NAME := orion-container-toolkit
MLU_ENV_SETUP_NAME := orion-mlu-env-setup
ORION_CONFIG_CONTAINERD_NAME := orion-config-containerd
ORION_CONFIG_CONTAINERD_CGROUPV2_NAME := orion-config-containerd-cgroupv2
ORION_CONFIG_CRO_NAME := orion-config-crio
ORION_CONFIG_DOCKER_NAME := orion-config-docker

LIB_VERSION := 3.5.0
PKG_REV := 1

TOOLKIT_VERSION := 1.5.0
GOLANG_VERSION  := 1.16.3
RUNTIME_VERSION ?= $(shell git describe --tags --always)
MODULE := github.com/NVIDIA/orion-container-runtime
LDFLAGS:=--ldflags "-extldflags=-Wl,-z,lazy -s -w \
		-X 'main.Version=${RUNTIME_VERSION}' \
		-X 'main.Branch=$(shell git rev-parse --abbrev-ref HEAD)' \
		-X 'main.BuildNo=$(shell git rev-parse HEAD)' \
		-X 'main.BuildTime=$(shell date +'%Y-%m-%d %H:%M:%S')'"

TRIVY := trivy

# By default run all native docker-based targets
docker-native:
include $(CURDIR)/docker/docker.mk

binaries: trivy
	go build -trimpath -o "orion/bin/$(LIB_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(LIB_NAME)
# 如果提示找不到 -lcndev ，请将 orion/lib/libcndev 放到 /usr/lib 或者 /usr/lib/x86_64-linux-gnu 目录下
	go build -tags mlu -trimpath -o "orion/bin/$(LIB_NAME)-mlu" ${LDFLAGS} $(MODULE)/cmd/$(LIB_NAME)
	go build -tags dl -trimpath -o "orion/bin/$(LIB_NAME)-dl" ${LDFLAGS} $(MODULE)/cmd/$(LIB_NAME)
	go build -trimpath -o "orion/bin/$(TOOLKIT_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(TOOLKIT_NAME)
	go build -trimpath -o "orion/bin/$(MLU_ENV_SETUP_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(MLU_ENV_SETUP_NAME)

	go build -trimpath -o "orion/bin/$(ORION_CONFIG_CONTAINERD_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(ORION_CONFIG_CONTAINERD_NAME)
	go build -trimpath -o "orion/bin/$(ORION_CONFIG_CONTAINERD_CGROUPV2_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(ORION_CONFIG_CONTAINERD_CGROUPV2_NAME)
	go build -trimpath -o "orion/bin/$(ORION_CONFIG_CRO_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(ORION_CONFIG_CRO_NAME)
	go build -trimpath -o "orion/bin/$(ORION_CONFIG_DOCKER_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(ORION_CONFIG_DOCKER_NAME)
binaries-arm: trivy
	GOOS=linux GOARCH=arm64 GOARM=7 CGO_ENABLED=1 CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ AR=aarch64-linux-gnu-ar go build -trimpath -o "orion/bin/$(LIB_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(LIB_NAME)
	go build -tags mlu -trimpath -o "orion/bin/$(LIB_NAME)-mlu" ${LDFLAGS} $(MODULE)/cmd/$(LIB_NAME)
	go build -tags dl -trimpath -o "orion/bin/$(LIB_NAME)-dl" ${LDFLAGS} $(MODULE)/cmd/$(LIB_NAME)
	GOOS=linux GOARCH=arm64 GOARM=7 CGO_ENABLED=1 CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ AR=aarch64-linux-gnu-ar go build -trimpath -o "orion/bin/$(TOOLKIT_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(TOOLKIT_NAME)
	GOOS=linux GOARCH=arm64 GOARM=7 CGO_ENABLED=1 CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ AR=aarch64-linux-gnu-ar go build -trimpath -o "orion/bin/$(MLU_ENV_SETUP_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(MLU_ENV_SETUP_NAME)
	GOOS=linux GOARCH=arm64 GOARM=7 CGO_ENABLED=1 CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ AR=aarch64-linux-gnu-ar go build -trimpath -o "orion/bin/$(ORION_CONFIG_CONTAINERD_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(ORION_CONFIG_CONTAINERD_NAME)
	GOOS=linux GOARCH=arm64 GOARM=7 CGO_ENABLED=1 CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ AR=aarch64-linux-gnu-ar go build -trimpath -o "orion/bin/$(ORION_CONFIG_CONTAINERD_CGROUPV2_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(ORION_CONFIG_CONTAINERD_CGROUPV2_NAME)
	GOOS=linux GOARCH=arm64 GOARM=7 CGO_ENABLED=1 CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ AR=aarch64-linux-gnu-ar go build -trimpath -o "orion/bin/$(ORION_CONFIG_CRO_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(ORION_CONFIG_CRO_NAME)
	GOOS=linux GOARCH=arm64 GOARM=7 CGO_ENABLED=1 CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ AR=aarch64-linux-gnu-ar go build -trimpath -o "orion/bin/$(ORION_CONFIG_DOCKER_NAME)" ${LDFLAGS} $(MODULE)/cmd/$(ORION_CONFIG_DOCKER_NAME)

version:
	orion/generate_version.sh

sync-server0:
	bash -c "cp orion/Dockerfile-amd64 orion/Dockerfile"
	bash -c "rsync -rptv orion/{bin,conf,hooks,lib,Dockerfile,install_orion.sh,uninstall.sh,entrypoint.sh,README.txt,kata} server0:/shared_mnt/orionx-cicd/orionx-container-runtime/$(RUNTIME_VERSION)/"
sync-server0-arm:
	bash -c "cp orion/Dockerfile-arm64 orion/Dockerfile"
	bash -c "rsync -rptv orion/{bin,conf,hooks,lib,Dockerfile,install_orion.sh,uninstall.sh,entrypoint.sh,README.txt,kata} server0:/shared_mnt/orionx-cicd/orionx-container-runtime/$(RUNTIME_VERSION)-arm/"
build: binaries
	go build  $(MODULE)/... ${LDFLAGS}

# Define the check targets for the Golang codebase
MODULE := .
.PHONY: check fmt assert-fmt ineffassign lint misspell vet
check: assert-fmt lint misspell vet
fmt:
	go list -f '{{.Dir}}' $(MODULE)/... \
		| xargs gofmt -s -l -w

assert-fmt:
	go list -f '{{.Dir}}' $(MODULE)/... \
		| xargs gofmt -s -l > fmt.out
	@if [ -s fmt.out ]; then \
		echo "\nERROR: The following files are not formatted:\n"; \
		cat fmt.out; \
		rm fmt.out; \
		exit 1; \
	else \
		rm fmt.out; \
	fi

ineffassign:
	ineffassign $(MODULE)/...

lint:
	# We use `go list -f '{{.Dir}}' $(MODULE)/...` to skip the `vendor` folder.
	go list -f '{{.Dir}}' $(MODULE)/... | xargs golint -set_exit_status

misspell:
	misspell $(MODULE)/...

vet:
	go vet $(MODULE)/...

MOCK_RUNC=$(CURDIR)/runc
mock-runc:
	@(printf '#!/bin/bash\necho mock runc') > $(MOCK_RUNC)
	@chmod +x $(MOCK_RUNC)

mock-hook:
	[ ! -e /etc/nvidia-container-runtime ] && mkdir /etc/nvidia-container-runtime || true
	[ ! -e /etc/nvidia-container-runtime/config.toml ] && echo "" > /etc/nvidia-container-runtime/config.toml || true
	[ ! -e /usr/bin/nvidia-container-runtime-hook ] && echo "" > /usr/bin/nvidia-container-runtime-hook && chmod +x /usr/bin/nvidia-container-runtime-hook || true

test: build mock-runc mock-hook
	@go test -v -coverprofile=coverage.out $(MODULE)/...
	@${RM} $(MOCK_RUNC)

.PHONY: package docker docker-package docker-test trivy

clean:
	rm -rf orion-container-runtime orion-container-toolkit orion-mlu-env-setup
	rm -rf orion-runtime-*.tar.gz
	rm -rf orion/docker/orion-runtime-*.tar.gz

package:
	bash orion/build_orion.sh $(RUNTIME_VERSION)

docker:
	mv orion-runtime-$(RUNTIME_VERSION).tar.gz orion/docker/
	cd orion/docker/ && $(DOCKER) build -t orion-runtime:$(RUNTIME_VERSION) .

docker-package:
	docker save orion-runtime:$(RUNTIME_VERSION) -o orion-runtime-image-$(RUNTIME_VERSION).tar.gz

docker-test:
	$(DOCKER) run \
		--rm \
		-e GOCACHE=/tmp/.cache \
		-v $(PWD):$(PWD) \
		-w $(PWD) \
		golang:$(GOLANG_VERSION) \
			make test

trivy:
	if [ -n "`which $(TRIVY)`" ]; then $(TRIVY) fs .; fi
