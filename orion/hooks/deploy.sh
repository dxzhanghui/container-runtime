#!/bin/bash

origin_path=$PATH
export PATH=$PATH:/usr/bin:/usr/local/bin:/bin

# TODO: This should be bumped on each update of this script.
version_info="Updated on: July 31, 2023"$'\n'\
"Options: rohv"

product="orion"
up_product="ORION"
if [ -n "$OPT_UNAME" ]; then
	product=$(echo $OPT_UNAME|tr '[A-Z]' '[a-z]')
	up_product=$(echo $product | tr '[a-z]' '[A-Z]')
fi
real_env=${up_product}_RUNTIME_ENABLE_ENV_CONF
ENV_RUNTIME_ENABLE_ENV_CONF=${!real_env}
real_env=${up_product}_DEVICE_ENABLE
ENV_DEVICE_ENABLE=${!real_env}
real_env=${up_product}_DEVICE_ENABLE
ENV_DEVICE_ENABLE=${!real_env}
real_env=${up_product}_DEVICE_TYPE
ENV_DEVICE_TYPE=${!real_env}
real_env=${up_product}_PROTOCOL
ENV_PROTOCOL=${!real_env}
ENV_PRODUCT=$product

default_base_path=/opt/${product}/${product}_runtime

os_version=""
rootfs=""
# Remove quotes
remove_quotes() {
    temp="$1"
    temp=${temp%\'}
    temp=${temp#\'}
    echo "${temp}"
}
print_help() {
    echo "Usage: $0 options"

    echo "-r, --root        Behaves the same as rootfs, but works only for mount query."
    echo "                  Newly added for compatibility"
    echo "-o, --os-version  Just for debug, DO NOT USE"
    echo "-h, --help        Print this help message"
    echo "-v, --version     Displays version of this script."
    echo "                  Overwrites all other options other than -h/--help"
}
declare -A mount_map
declare -A env_map


process_conflict_file() {
    key=$1
    val=$2
	if [ -n "${mount_map[$key]}" ] && [ -f "${mount_map[$key]}" ]; then
		`cat "$val" >> ${mount_map[$key]}`
	else
		filename=""
   		names=`echo "$val" | sed "s/\// /g"`
   		for i in $names
   		do
			filename=$i
		done
		if [ -n $filename ]; then
			mount_map[$key]="/opt/${product}/containers/${SANDBOX_ID}/$filename"
            if [ ! -d /opt/${product}/containers/${SANDBOX_ID} ]; then
                mkdir -p /opt/${product}/containers/${SANDBOX_ID}
            fi
			`cat "$val" > ${mount_map[$key]}`
		fi
	fi
}
process_env() {
    key=$1
    val=$2
    new_val=$val
	if [ -n "${env_map[$key]}" ]; then
        new_val="${env_map[$key]}:$val"
    fi
    env_map[$key]=$new_val
}
process_mount_info() {
while read line; do
	key=`echo "$line" |awk '{print $1}'`
	val=`echo "$line" |awk '{print $2}'`
	flag=`echo "$line" |awk '{print $3}'`
	#echo $line
	if [ -n "$flag" ]; then
        case "$flag" in
        1)
	        # for collected map, we should create a new file to collect the info from all protocols
            process_conflict_file $key $val
            ;;
        2)
            #for env, we should add the env to the list
            process_env $key $val
            ;;
        *)
        >&2 echo "Unrecognized option: $flag"
        print_help >&2
        exit 1
    esac
	else
		mount_map[$key]="$val"
	fi
done <<< "$1"
}


process_arch() {
    deploy_file="$default_base_path/$1/$2/current/deploy.sh"
    mount_path="$default_base_path/$1/$2"
    if [ -f $deploy_file ]; then
        cmd="$deploy_file  -r $rootfs -m $mount_path -p $mount_path/current"
        result=`$cmd`
	    if [ -n "${result}" ]; then
		    process_mount_info "${result}"
	    fi
    else
        >&2 echo "Could not find arch deploy file $deploy_file, aborting"
        exit 1
    fi
}

import_env_conf() {
    `mkdir -p /opt/${product}/containers/${SANDBOX_ID}`
    res="[ENV]"
    keys=`cat $env_key_file`
    while read key; do
        if [ -n "${key}" ]; then
	        val=`eval echo '$'$key`
	        if [ -n "${val}" ]; then
                res="$res""\n""$key=""${val}"
	        fi
        fi
    done <<< "${keys}"
    echo -e "$res" > $conf_file
    code=$?

    if [ $code != 0 ]; then
        >&2 echo "Could not write env conf file, aborting"
        return 1
    fi
}

import_env() {
if [ -z "${ENV_RUNTIME_ENABLE_ENV_CONF}" ] || [ "${ENV_RUNTIME_ENABLE_ENV_CONF}" == "0" ] || [ "${ENV_RUNTIME_ENABLE_ENV_CONF}" == "false" ]; then
    >&2 echo "Ignore importing env.conf due to config"
    return 0
fi

env_key_file="/etc/orion/orion_env_key.list"
if [ ! -f ${env_key_file} ]; then
    >&2 echo "Env key file not found, ignore importing env.conf"
    return 0
fi

conf_file="/opt/${product}/containers/${SANDBOX_ID}/env.conf"

import_env_conf

if [ -f $conf_file ]; then
    echo "/etc/${product}/env/env.conf $conf_file"
fi
}

# Parse arguments
opts=`getopt -o o:r:hv -l os-version:,root:,help,version -- $@`
if [ $? -ne 0 ]; then
    print_help
    exit 1
fi
set -- $opts

print_version=0
while [ $# -gt 0 ]; do
    case "$1" in
    -o|--os-version)
        os_version=`remove_quotes $2`
        shift
        ;;
    -r|--root)
        rootfs=`realpath $(remove_quotes $2)`
        shift
        ;;
    -h|--help)
        print_help
        exit 0
        ;;
    -v|--version)
        print_version=1
        ;;
    --)
        shift
        break
        ;;
    *)
        >&2 echo "Unrecognized option: $1"
        >&2 print_help
        exit 1
    esac
    shift
done

if [ $print_version -eq 1 ]; then
    echo "$version_info"
    exit 0
fi

if [ -z "${rootfs}" ]; then
    >&2 echo "No rootfs specified, aborting"
    exit 1
fi

if [ -z "${SANDBOX_ID}" ]; then
    >&2 echo "Container id not specified, aborting"
    exit 1
fi


import_env
if [ -n "${ENV_DEVICE_ENABLE}" ] && [ "${ENV_DEVICE_ENABLE}" != "0" ] && [ "${ENV_DEVICE_ENABLE}" != "false" ] && [ -z "${ENV_DEVICE_TYPE}" ]; then
    ENV_DEVICE_TYPE=GPU
    ENV_PROTOCOL=cuda
fi

device_type=`echo "${ENV_DEVICE_TYPE}"|tr A-Z a-z`
protocols=`echo "${ENV_PROTOCOL}" | sed "s/,/ /g"`
if [ "${device_type}" == "mixed" ] || [ $(echo "${protocols}" | tr A-Z a-z) == "cuda2x" ]; then
    device_type="gpu" # force mount as gpu
fi
device_path=${default_base_path}/${device_type}
if [ ! -d $device_path ]; then
	>&2 echo "No devices installed for ${ENV_DEVICE_TYPE}, aborting"
    exit 1
fi
if [ -z "${protocols}" ]; then
    protocols=`ls ${device_path}`
	if [ -z "${protocols}" ]; then
		>&2 echo "No protocols installed for ${ENV_DEVICE_TYPE}, aborting"
        exit 1
    fi
fi
for proto in $protocols; do
    protocol=`echo ${proto}|tr A-Z a-z`
    if [ "${protocol}" == "cuda2x" ]; then
        process_arch "gpu" "cuda"  # force mount as cuda
        continue
    fi
    process_arch "${device_type}" "${protocol}"
done
for key in ${!mount_map[*]}; do
    echo "${key} ${mount_map[$key]}"
done
for key in ${!env_map[*]}; do
    echo "${key} ${env_map[$key]} 2"
done

export PATH=$origin_path