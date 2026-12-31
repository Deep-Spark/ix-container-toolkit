#!/bin/bash

# # When called, the process ends.
# Args:
# 	$1: The exit message (print to stderr)
# 	$2: The exit code (default is 1)
# if env var _PRINT_HELP is set to 'yes', the usage is print to stderr (prior to $1)
# Example:
# 	test -f "$_arg_infile" || _PRINT_HELP=yes die "Can't continue, have to supply file as an argument, got '$_arg_infile'" 4
die()
{
	local _ret="${2:-1}"
	test "${_PRINT_HELP:-no}" = yes && print_help >&2
	echo "$1" >&2
	exit "${_ret}"
}

die_with_msg() {
    MSG=$1
    CODE=$2
    echo -e "${MSG}" >&2
    exit $CODE
}

# Function that evaluates whether a value passed to it begins by a character
# that is a short option of an argument the script knows about.
# This is required in order to support getopts-like short options grouping.
begins_with_short_option()
{
	local first_option all_short_options='h'
	first_option="${1:0:1}"
	test "$all_short_options" = "${all_short_options/$first_option/}" && return 1 || return 0
}

# THE DEFAULTS INITIALIZATION - OPTIONALS
_arg_install="on"


# Function that prints general usage of the script.
# This is useful if users asks for it, or if there is an argument parsing error (unexpected / spurious arguments)
# and it makes sense to remind the user how the script is supposed to be called.
print_help()
{
    if [ -n "${PROJ_DESCRIPTION}" ];then
        printf "${PROJ_DESCRIPTION}\n\n"
    fi
	printf '%s\n' "Help msg for ${PROJ_NAME}"
	printf 'Usage: %s [--install|--uninstall] [-h|--help]\n' "$0"
	printf '\t%s\n' "--install: Install (default)"
	printf '\t%s\n' "--uninstall: Uninstall using the install manifest"
	printf '\t%s\n' "-h, --help: Prints help"
}


# The parsing of the command-line
parse_commandline()
{
	while test $# -gt 0
	do
		_key="$1"
		case "$_key" in
			# The install argurment doesn't accept a value,
			# we expect the --install, so we watch for it.
            --install)
				_arg_install="on"
                ;;
            --uninstall)
                _arg_install="off"
				;;
			# See the comment of option '--install' to see what's going on here - principle is the same.
			-h|--help)
				print_help
				exit 0
				;;
			# We support getopts-style short arguments clustering,
			# so as -h doesn't accept value, other short options may be appended to it, so we watch for -h*.
			# After stripping the leading -h from the argument, we have to make sure
			# that the first character that follows coresponds to a short option.
			-h*)
				print_help
				exit 0
				;;
			*)
				_PRINT_HELP=yes die "FATAL ERROR: Got an unexpected argument '$1'" 1
				;;
		esac
		shift
	done
}

check_privilege() {
    if  [ "$ROOT_REQUIRED" -eq 1 ] && [ "$EUID" -ne 0 ]
        then echo "Please run as root."
        exit
    fi
}

# Check if all required packages are installed
check_requirement() {
    _requirement=("md5sum" ${PROJ_REQUIREMENTS[@]})
    _is_missing=0
    for i in "${_requirement[@]}";
    do 
        if ! command -v $i &> /dev/null
        then
            echo "$i could not be found. Please install it."
            _is_missing=1
        fi
    done
    if [ $_is_missing -eq 1 ];then
        exit 1
    fi
}

do_record_md5_file() {
    echo "IX_FILE $(md5sum $DEST/$FILE_BASENAME)" >> $PROJ_INSTALL_MANIFEST
}

do_copy_files() {
    SRC=$1
    DEST=$2
    FILES=$(ls $SRC)
    for FILE in $FILES
    do
        FILE_BASENAME=$(basename $FILE)
        echo "Installing $FILE_BASENAME in $DEST"
        cp -rf $FILE $DEST
        do_record_md5_file $DEST/$FILE_BASENAME
    done
}

prepare_dir() {
    DIR=$1
    OP=$2
    if [ "$OP" == "clean" ];then
        rm -rf $DIR
    fi

    do_create_dir $DIR
}

do_create_dir() {
    echo "Creating directories..."

    if [ -d $1 ];then
        return
    fi

    mkdir -p $1
    echo "DIR $1" >> $PROJ_INSTALL_MANIFEST
}

# dummpy function
do_proj_pre_install () {
    :
}
do_proj_install () {
    :
}
do_proj_post_install () {
    :
}
do_proj_pre_uninstall () {
    :
}

do_proj_post_uninstall () {
    :
}

# a help func to install service and enable, start it
_refresh_services() {
    SERVICE_ROOT="/lib/systemd/system"
    SERVICE_FILE=$1
    SERVICE_NAME=$2
    echo -e "\nInstalling service: ${SERVICE_NAME} ..."
    do_stop_service "$SERVICE_NAME"
    do_copy_files $SERVICE_FILE $SERVICE_ROOT
    systemctl daemon-reload
    do_start_service "$SERVICE_NAME"
    do_enable_service "$SERVICE_NAME"
}

do_service_op() {
    SERVICE=$1
    OP=$2
    case $OP in
        start)
            do_start_service "$SERVICE"
            ;;
        stop)
            do_stop_service "$SERVICE"
            ;;
        enable)
            do_enable_service "$SERVICE"
            ;;
        disable)
            do_disable_service "$SERVICE"
            ;;
        *)
            echo "Invalid operation"
            exit 1
            ;;
    esac
    if [ $? -ne 0 ]; then
        echo "Failed to $OP $SERVICE"
        exit 1
    fi
}

do_check_service_status() {
    SERVICE=$1
    systemctl is-active --quiet "$SERVICE" 2>&1 > /dev/null
}
do_enable_service() {
    SERVICE=$1
    echo "Enabling service $SERVICE ..."
    systemctl enable "$SERVICE"
}

do_disable_service() {
    SERVICE=$1
    echo "Enabling service $SERVICE ..."
    systemctl disable "$SERVICE"
}

do_start_service() {
    SERVICE=$1
    echo "Starting service $SERVICE ..."
    systemctl start "$SERVICE"
}

do_stop_service() {
    SERVICE=$1
    echo "Stopping service $SERVICE ..."
    systemctl is-active "$SERVICE" -q && systemctl stop "$SERVICE"
}

do_check_and_remove_file() {
    FILE=$1
    MD5SUM=$2
    if ! [ -f "$FILE" ]; then
        echo "SKIP: File $FILE not exist"
        return
    fi
        echo "$MD5SUM $FILE" | md5sum -c --quiet -
        if [ $? -eq 0 ]; then
            echo "Remove file $FILE"
            rm -f "$FILE"
        else
            echo "File $FILE md5sum not match. skip" >&2
        fi
}

# parse manifest.
# TYPE,ITEM_META ITEM
# IX_FILE,MD5SUM FILE_PATH
do_uninstall_manifest() {
    while read -r line; do
        IFS=', ' read -r TYPE ITEM_META ITEM <<< "$line"
        case "$TYPE" in
            IX_FILE)
                do_check_and_remove_file "$ITEM" "$ITEM_META"
                ;;
            *)
                echo "Unknown type: $TYPE"
                ;;
        esac
    done < ${PROJ_INSTALL_MANIFEST}

}
_global_manifest_home="/var/log/iluvatarcorex"
check_proj_meta() {
    if [ -z "$PROJ_NAME" ] || [ -z "$PROJ_VERSION" ];then
        echo "Please set PROJ_NAME, PROJ_VERSION, PROJ_DESCRIPTION, PROJ_INSTALL_MANIFEST in proj.env"
        exit 1
    fi
    if [ -z "$PROJ_DESCRIPTION" ];then
        PROJ_DESCRIPTION="A Installer for $PROJ_NAME"
    fi
    if [ -z "$PROJ_INSTALL_MANIFEST" ];then
        PROJ_INSTALL_MANIFEST="${_global_manifest_home}/$PROJ_NAME/install_manifest.txt"
    fi
}

ROOT_REQUIRED=1
# PROJ_NAME
# PROJ_VERSION
# PROJ_DESCRIPTION
# PROJ_REQUIREMENTS
# PROJ_INSTALL_MANIFEST
# source .proj.env

source container_toolkit.sh

echo ""

check_proj_meta

# Now call all the functions defined above that are needed to get the job done
parse_commandline "$@"

# OTHER STUFF GENERATED BY Argbash

### END OF CODE GENERATED BY Argbash (sortof) ### ])
# [ <-- needed because of Argbash

# ] <-- needed because of Argbash

check_privilege
check_requirement

do_install() {
    mkdir -p ${PROJ_INSTALL_MANIFEST%/*}
    printf "" > ${PROJ_INSTALL_MANIFEST}
    do_proj_pre_install
    do_proj_install
    do_proj_post_install    
}

do_uninstall() {
    do_proj_pre_uninstall
    [ -f ${PROJ_INSTALL_MANIFEST} ] || die_with_msg "No install manifest found. Uninstall finished."
    do_uninstall_manifest

    # clean general proj file.
    rm -fr $_global_manifest_home/$PROJ_NAME
    echo "$PROJ_NAME uninstalled."
    do_proj_post_uninstall
}

if [ $_arg_install == "on" ];then
    do_install
else
    do_uninstall
fi