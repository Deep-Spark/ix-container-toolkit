# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.

LIB_NAME := ix-container-toolkit
VERSION ?= 5.1.0
ARCH ?= x86_64
GOOS := linux
GOARCH := amd64

ifeq ($(ARCH),arm64)
GOARCH := arm64
endif
ifeq ($(ARCH),aarch64)
ARCH := aarch64
GOARCH := arm64
endif

REGISTRY ?= registry.iluvatar.com.cn/k8s
IMAGE_NAME := $(REGISTRY)/$(LIB_NAME)
IMAGE_TAG ?= $(VERSION)-$(ARCH)
IMG ?= $(IMAGE_NAME):$(IMAGE_TAG)

GOLANG_VERSION ?= 1.26.9
BUILD_DIR := build
DOCKER ?= docker
