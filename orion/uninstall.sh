#!/bin/bash
set -e
user_name=${OPT_UNAME:-"orion"}

function print_help() {
  echo "
Name:
  Orion containerd/docker runtime uninstaller

Options:
  -q, --quiet just run script without prompt.
  -h, --help show help message

Examples:
  sudo $0
  sudo $0 -q true
"
}

#check python dependency
set +e
python_interpreter="python"
PACKAGE_PATH=$(realpath $(dirname $0))
which python  >> /dev/null 2>&1
if [ $? == 1 ]; then
  which python3 >> /dev/null 2>&1
  if [ $? == 1 ]; then
  echo "Error. Neither python nor python3 is found in this machine. Please install python or python3 before installing." 1>&2
  exit 1
  fi
  python_interpreter="python3"
fi

set -e

set +e
GETOPT_ARGS=$(getopt -o q:h -al quiet:,help: -- "$@")
if [ $? == 1 ]; then
  print_help
  exit 1
fi
set -e

eval set -- "$GETOPT_ARGS"
while [ -n "$1" ]
do
  case "$1" in
    -q|--quiet) confirm="y"; shift 2;;
    -h|--help) print_help; exit 0;;
    *) echo $1,$2; break ;;
  esac
done

if [ -z "$confirm" ]; then
  read -p "Are you sure to remove orion-container-runtime(y/n)?" confirm
  while [ "${confirm}x" != "yx" -a "${confirm}x" != "nx" -a "${confirm}x" != "Yx" -a "${confirm}x" != "Nx" ]
    do
      read -p "Input error,please enter(y/n):  " confirm
    done
fi

if [ "${confirm}x" == "nx" -o "${confirm}x" == "Nx" ];then
   echo "Remove canceled by input."
   exit 0
fi

echo "start remove orion-container-runtime."


runtime_config_path="/opt/${user_name}/${user_name}_runtime"

if [ -d /etc/orion ];then
  echo "removing orion container runtime config file."
	a=(`ls /etc/orion`)
	if [ ${#a[@]} == 1 -a ${a[0]} == "orion_runtime.json" ];then
		rm -vrf /etc/orion
	else
		[ -f /etc/orion/orion_runtime.json ] && rm -vrf /etc/orion/orion_runtime.json
	fi
fi

echo "removing orion container runtime data file."
[ -d ${runtime_config_path} ] && rm -vrf ${runtime_config_path}/bin/{orion-env-setup,orion-mlu-env-setup,orion-get-cuda-version} && rm -vrf ${runtime_config_path}/hooks

if [ -f /etc/containerd/config_orion_bak.toml ];then
  default_runtime=$(cat /etc/containerd/config_orion_bak.toml | grep "default_runtime_name" | awk -F \" '{print $2}')
  pattern='^[a-zA-Z0-9_-]+$'
  if [[ ! "$default_runtime" =~ $pattern ]];then
    echo "not matched"
    default_runtime="default"
  fi
  rm -vrf /etc/containerd/config_orion_bak.toml
  echo "restoring containerd config."
  $python_interpreter ${PACKAGE_PATH}/bin/revise_containerd.py restore ${default_runtime}
  systemctl restart containerd
elif [ -f /etc/docker/daemon_bak.json ];then
  default_runtime=$(cat /etc/docker/daemon_bak.json |grep "default-runtime"|awk -F \" '{print $4}')
  pattern='^[a-zA-Z0-9_-]+$'
  if [[ ! "$default_runtime" =~ $pattern ]];then
    echo "not matched"
    default_runtime="runc"
  fi
  echo "restoring docker config."
  rm -vrf /etc/docker/daemon_bak.json
  $python_interpreter ${PACKAGE_PATH}/bin/revise_docker.py restore ${default_runtime}
  pkill -SIGHUP dockerd # equal to "kill -SIGHUP $(pidof dockerd)"
elif [ -f /etc/crio/crio_bak.conf ];then
  #TODO: use restore instead of mv
  echo "restoring crio config."
  mv /etc/crio/crio_bak.conf /etc/crio/crio.conf
  systemctl restart crio
fi

echo "remove orion container runtime success"
