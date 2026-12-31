#!/bin/bash

# declare project meta
ROOT_REQUIRED=1
PROJ_NAME="ix-container-runtime"
PROJ_VERSION="5.1.0"
PROJ_REQUIREMENTS=("sed" "jq")
PROJ_DESCRIPTION="This is package for ix-container-toolkit"
PROJ_INSTALL_MANIFEST="/var/log/iluvatarcorex/ix-container-runtime/ix-container-runtime.install"

CONF_DIR="/etc/ix-container-runtime"
# . pkg_installer.sh

_get_proj_version() {
    set -x
    _version=$(./bin/ix-container-runtime --version | sed -n 's/^.*spec: //p')
    if [ -n "$_version" ]; then
        PROJ_VERSION=$_version
    fi
    set +x
}

do_proj_install() {
    echo "Installing ix-container-toolkit"
    do_copy_files "./bin/ix-ctk" "/usr/local/bin"
    do_copy_files "./bin/ix-container-runtime" "/usr/local/bin"
    do_copy_files "./bin/ix-container-runtime.cdi" "/usr/local/bin"
    do_copy_files "./bin/ix-container-runtime.legacy" "/usr/local/bin"
    do_copy_files "./bin/ix-cdi-hook" "/usr/local/bin"
    mkdir -p "$CONF_DIR"
    do_copy_files "./etc/config.toml" "$CONF_DIR"
}

do_proj_post_install() {
    echo -e "\n$PROJ_NAME successfully installed."
    echo "Please set container runtime with ix-ctk, and restart Dockerd."
}

do_proj_pre_uninstall() {
    echo "Uninstalling $PROJ_NAME ..."
}

do_proj_post_uninstall() {
    rmdir "$CONF_DIR" 2>/dev/null || true
    echo -e "\n$PROJ_NAME successfully uninstalled."
    echo "If you configured docker/containerd/crio with ix-ctk, revert those settings and restart the runtime."
}

# _get_proj_version
# echo " PROJ_VERSION:$PROJ_VERSION"
