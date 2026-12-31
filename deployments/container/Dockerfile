# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.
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

FROM ubuntu:22.04

ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update \
 && apt-get upgrade -y --no-install-recommends \
 && rm -rf /var/lib/apt/lists/*

ARG VERSION="N/A"

COPY build/ix-ctk-installer /work/ix-ctk-installer
COPY build/ix-container-runtime /artifacts/ix-container-runtime
COPY build/ix-container-runtime.cdi /artifacts/ix-container-runtime.cdi
COPY build/ix-container-runtime.legacy /artifacts/ix-container-runtime.legacy
COPY build/ix-ctk /artifacts/ix-ctk
COPY build/ix-cdi-hook /artifacts/ix-cdi-hook

RUN chmod +x /work/ix-ctk-installer /artifacts/ix-container-runtime /artifacts/ix-container-runtime.cdi /artifacts/ix-container-runtime.legacy /artifacts/ix-ctk /artifacts/ix-cdi-hook \
    && ln -s /work/ix-ctk-installer /work/ix-toolkit

WORKDIR /work
ENV PATH=/work:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
ENV IX_VISIBLE_DEVICES=void

LABEL name="Iluvatar CoreX Container Toolkit Installer"
LABEL vendor="Iluvatar CoreX"
LABEL version="${VERSION}"
LABEL summary="Installs the IX Container Toolkit onto the host and configures the container runtime"
LABEL description="See summary"

ENTRYPOINT ["/work/ix-ctk-installer"]
