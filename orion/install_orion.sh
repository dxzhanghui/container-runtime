#!/bin/bash
# set -e
set -ex

cd `dirname $0`
PACKAGE_PATH=$(pwd)
user_name=${OPT_UNAME:-"orion"}
bin_install_dir="/usr/bin"
raw_install="false"

function print_help {
  echo "
Name:
  Orion containerd/docker runtime installer

Options:
  -o, --override-config=false override existing configuration files. Default : false
  -e, --engine=<engine> specify the engine to use, support docker and containerd also support numeric 1 and 2.
        if not set, auto detect and read from prompt. Default : none
  -b, --bin-dir=<path> specify the binary installation directory. Default: /usr/bin
  -r, --raw=<bool> if do config without python
  -v, --version print version information of the installer
  -h, --help show help message

Examples:
  sudo $0 -o true
  sudo $0 -o true -e docker
  sudo $0 -o true -e docker -b /opt/bin
  sudo $0 -o true -e docker -b /opt/bin -r true
"
}

# handle help param
# shellcheck disable=SC2166
if [ "$1" == "-h" -o "$1" == "--help" -o "$1" == "help"  ];then
  print_help
  exit 0
fi

# handle version param
# shellcheck disable=SC2166
if [ "$1" == "-v" -o "$1" == "--version" -o "$1" == "version" ];then
  cat version.txt|grep "Orion Container Runtime,Version"
  exit 0
fi

if [ "$(id -u)" != "0" ]; then
  echo "Error. Root privilege is required to install Orion container/docker runtime."
  exit 1
fi

# #check python dependency
# set +e
# python_interpreter="python"
# which python  >> /dev/null 2>&1
# if [ $? == 1 ]; then
#   which python3 >> /dev/null 2>&1
#   if [ $? == 1 ]; then
#   echo "Error. Neither python nor python3 is found in this machine. Please install python or python3 before installing." 1>&2
#   exit 1
#   fi
#   python_interpreter="python3"
# fi

# set -e

runtime_config_path="/opt/${user_name,,}/${user_name,,}_runtime"
kata_precreate_path=/etc/kata-containers/precreate
kata_prestart_hooks_path=/etc/kata-containers/hooks
kata_orion_script_path=/etc/kata-containers/orion.sh

# handler options
set +e
GETOPT_ARGS=$(getopt -o c:o:e:b:h:r:f -al client-dir:,override-config:,engine:,bin-dir:,help:,raw:,force: -- "$@")
if [ $? == 1 ]; then
  print_help
  exit 1
fi
set -e

eval set -- "$GETOPT_ARGS"
while [ -n "$1" ]
do
  case "$1" in
    -o|--override-config) override_config=$2; shift 2;;
    -e|--engine) engine_type=$2; shift 2;;
    -f|--force) force=$2; shift 2;;
    -b|--bin-dir) bin_install_dir=$2; shift 2;;
    -r|--raw) raw_install=$2; shift 2;;
    --) break ;;
    *) echo $1,$2; break ;;
  esac
done

if [ "${raw_install}" = "true" ]; then
  echo "Raw install mode enabled: will skip python-based config"
else
  #check python dependency
  set +e
  python_interpreter="python"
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
fi

if [ -z "$override_config"  ]; then
  echo "--override-config flag is not set. Existing configuration files are keeped. Default value is false."
  override_flag="-n"
elif [ "$override_config" = "true" ]; then
  echo "--override-config flag is set as true. Existing configuration files will be updated."
  override_flag=""
else
  echo "--override-config flag is set as non-true. Existing configuration files are keeped."
  override_flag="-n"
fi



# 验证二进制目录是否存在
if [ ! -d "$bin_install_dir" ]; then
  echo "Binary installation directory '$bin_install_dir' does not exist. Creating..."
  mkdir -p "$bin_install_dir"
fi

echo "Binary installation directory: $bin_install_dir"


if [ -n "${engine_type}" ]; then
  case ${engine_type} in
    1|docker)
      engine_type=1
      ;;
    2|containerd)
      engine_type=2
      ;;
    3|k3s)
      engine_type=3
      ;;
    4|crio)
      engine_type=4
      ;;
    *)
      echo "Error. Enter 1(docker) , 2(containerd) ,3(k3s), 4(crio):  "
      exit 1
      ;;
  esac
else
  read -p "Enter 1(docker) , 2(containerd) ,3(k3s), 4(crio): " engine_type
    while [ "${engine_type}x" != "1x" -a "${engine_type}x" != "2x" -a "${engine_type}x" != "3x" -a "${engine_type}x" != "4x" ]
    do
      read -p "Input error,Enter  1(docker) , 2(containerd),3(k3s),4(crio): " engine_type
    done
fi

cp bin/orion-container-toolkit "$bin_install_dir/"
ln -vsf "$bin_install_dir/orion-container-toolkit" "$bin_install_dir/orion-container-runtime-hook"
cp bin/nvidia-container-cli "$bin_install_dir/"

mkdir -p ${runtime_config_path}/bin

cp bin/{orion-env-setup,orion-mlu-env-setup,orion-get-cuda-version} ${runtime_config_path}/bin/
chmod +x ${runtime_config_path}/bin/*

cp -r $override_flag hooks/ $runtime_config_path
mkdir -p /etc/orion/
cp $override_flag conf/* /etc/orion/

# kata
mkdir -p ${kata_precreate_path} ${kata_prestart_hooks_path}
# kata precreate hooks
cp $override_flag kata/precreate/* ${kata_precreate_path}
chmod +x ${kata_precreate_path}/*
# kata prestart hoooks
cp $override_flag kata/prestart/* ${kata_prestart_hooks_path}
cp $override_flag kata/orion.sh ${kata_orion_script_path}
chmod +x ${kata_prestart_hooks_path}/* ${kata_orion_script_path}

# Check existing of nvidida-container-runtime.
# If it is not existing, the binaries in current package will be used.

set +e
which nvidia-container-cli  >> /dev/null 2>&1
exist=$?
set -e

if [ "${bin_install_dir}" = "/usr/bin" ]; then
  if [ $exist != 0 ];then
    cp bin/nvidia-container-cli "$bin_install_dir/"
    if [ -d "/usr/lib64" ]; then
      cp lib/libnvidia-container.so.1 /usr/lib64/
    fi

    if [ -d "/usr/lib" ]; then
      cp lib/libnvidia-container.so.1 /usr/lib/
    fi

    # check existing of /sbin/ldconfig.real
    # only works on CentOS, otherwise may error
    if [ ! -e "/sbin/ldconfig.real" ]; then
      ln -vs /sbin/ldconfig /sbin/ldconfig.real
    fi

    mkdir -p /etc/nvidia-container-runtime/
    cp $override_flag conf/config.toml /etc/nvidia-container-runtime/
  else
    echo "nvidia-container-runtime is already existing. Skip installing nvidia container runtime."
  fi
else
  cp bin/nvidia-container-cli "$bin_install_dir/"
fi

set +e

cndevExist=$(ldd bin/orion-container-runtime-mlu|grep libcndev)  2>&1
cndevIsNotFound=$(ldd bin/orion-container-runtime-mlu|grep libcndev|grep "not found")  2>&1

dlmlExist=$(ldd bin/orion-container-runtime-dl|grep libdlml)  2>&1
dlmlIsNotFound=$(ldd bin/orion-container-runtime-dl|grep libdlml|grep "not found")  2>&1

set -e

if [[ "$cndevExist" != "" ]] && [[ "x$cndevIsNotFound" == "x" ]];then
  echo "this is a MLU node,libcndev is already installed，use mlu"
  cp bin/orion-container-runtime-mlu "$bin_install_dir/orion-container-runtime"
elif [[ "$dlmlExist" != "" ]] && [[ "x$dlmlIsNotFound" == "x" ]];then
  echo "this is a DengLin node, libdlml is already installed，use dlml"
  cp bin/orion-container-runtime-dl "$bin_install_dir/orion-container-runtime"
else
  echo "this is not a MLU node"
  cp bin/orion-container-runtime "$bin_install_dir/orion-container-runtime"
fi

set +e
chmod +x ${bin_install_dir}/orion*
semanage fcontext -a -t container_file_t  "/var/opt/orion/orion_runtime(/.*)?"
semanage fcontext -a -t container_file_t "/var/tmp/orion(/.*)?"
semanage fcontext -a -t container_file_t  "/opt/orion/orion_runtime(/.*)?"
restorecon -R -v /var/opt/orion/orion_runtime
restorecon -R -v /var/tmp/orion
restorecon -R -v /opt/orion/orion_runtime
set -e

function revise_containerd {
  set -ex
  # revise /etc/containerd/config.toml
  if [ ! -f "/etc/containerd/config.toml" ]; then
    mkdir /etc/containerd/
    containerd config default > /etc/containerd/config.toml

  else
    if [ ! -f /etc/containerd/config_orion_bak.toml ];then
      cp -a /etc/containerd/config.toml /etc/containerd/config_orion_bak.toml
    else
      cp -a /etc/containerd/config.toml{,.`date '+%Y-%m-%d-%H:%M:%S'`}
    fi
  fi

  cp -a /etc/containerd/config.toml /etc/containerd/config.toml.orion.tmp

  set +e
  cgroupVersion=$(stat -fc %T /sys/fs/cgroup/)
  use_shim_v2=$(echo "$USE_SHIM_V2" | tr '[:upper:]' '[:lower:]')

  echo "use_shim_v2: $use_shim_v2"
  echo $use_shim_v2
  if [ "$use_shim_v2" = "true" ] || [ "$cgroupVersion" = "cgroup2fs" ];then
    if [ "${raw_install}" = "true" ]; then
      /bin/bash -c "/opt/orion-runtime/bin/orion-config-containerd-cgroupv2"
    else
      $python_interpreter ${PACKAGE_PATH}/bin/revise_containerd_cgroup2.py
    fi
  else
    if [ "${raw_install}" = "true" ]; then
      /bin/bash -c "/opt/orion-runtime/bin/orion-config-containerd"
    else 
      $python_interpreter ${PACKAGE_PATH}/bin/revise_containerd.py
    fi
  fi
  # shellcheck disable=SC2181
  if [ $? != 0 ];then
    echo "Failed to update /etc/containerd/config.toml. Please manually configure the file."
    cp -a /etc/containerd/config_orion_bak.toml /etc/containerd/config.toml
    exit 1
  fi

  if diff -q /etc/containerd/config.toml /etc/containerd/config.toml.orion.tmp > /dev/null 2>&1; then
    echo "No changes detected in containerd configuration. Skipping restart."
    # rm -f /etc/containerd/config.toml.orion.tmp
    set -e
    return 0
  fi

  # rm -f /etc/containerd/config.toml.orion.tmp
  set -e
  
  # 这个 HUP 信号只是为了和下面 dockerd 的写法一致，实际上会被 containerd 当做停止信号，
  # 这样，在 containerd 停止后，由运行它的宿主机上的 supervisor 程序（如 systemd）再重新的启动起来
  # kill -SIGHUP $(pidof containerd)
  systemctl restart containerd
  echo "OrionX container runtime is installed."
}

function revise_docker {
  set -ex
  # revise /etc/docker/daemon.json
  if [ ! -f "/etc/docker/daemon.json" ]; then
    cat > /etc/docker/daemon.json <<EOF
{
    "default-runtime": "orion",
    "runtimes": {
    "orion": {
        "path": "$bin_install_dir/orion-container-runtime",
        "runtimeArgs": []
    }
  }
}
EOF
  else
    set +e
    if [ ! -f /etc/docker/daemon_bak.json ];then
      cp -a /etc/docker/daemon.json /etc/docker/daemon_bak.json
    else
      cp -a /etc/docker/daemon.json{,.`date '+%Y-%m-%d-%H:%M:%S'`}
    fi

    cp -a /etc/docker/daemon.json /etc/docker/daemon.json.orion.tmp

    if [ "${raw_install}" = "true" ]; then
      /bin/bash -c "/opt/orion-runtime/bin/orion-config-docker"
    else
      $python_interpreter bin/revise_docker.py
    fi

    # shellcheck disable=SC2181
    if [ $? != 0 ];then
      echo "Failed to update /etc/docker/daemon.json. Please manually configure the file."
      cp -a /etc/docker/daemon_bak.json /etc/docker/daemon.json
      exit 1
    fi

    set -e
  fi

  if diff -q /etc/docker/daemon.json /etc/docker/daemon.json.orion.tmp > /dev/null 2>&1; then
    echo "No changes detected in docker configuration. Skipping restart."
    rm -f /etc/docker/daemon.json.orion.tmp
    set -e
    return 0
  fi

  rm -f /etc/docker/daemon.json.orion.tmp

  kill -SIGHUP $(pidof dockerd)
  echo "OrionX docker runtime is installed."
}

function revise_crio {
  set -ex
  if [ ! -f "/etc/crio/crio.conf" ]; then
    echo "Error. crio config '/etc/crio/crio.conf' does not exist"
    exit 1
  else
    set +e
    if [ ! -f "/etc/crio/crio_bak.conf" ]; then
       cp -a /etc/crio/crio.conf /etc/crio/crio_bak.conf
    fi

    cp -a /etc/crio/crio.conf  /etc/crio/crio.conf.orion.tmp
    #only handle crio needs python3
    which python3 >> /dev/null 2>&1
    if [ $? == 1 ]; then
       echo "Error.  python3 is found in this machine. Please install python3 before installing crio" 1>&2
       exit 1
    fi
    if [ "${raw_install}" = "true" ]; then
      /bin/bash -c "/opt/orion-runtime/bin/orion-config-crio"
    else
      python3 "${PACKAGE_PATH}"/bin/revise_crio.py
    fi
  fi

  if diff -q /etc/crio/crio.conf  /etc/crio/crio.conf.orion.tmp > /dev/null 2>&1; then
    echo "No changes detected in crio configuration. Skipping restart."
    rm -f /etc/crio/crio.conf.orion.tmp
    return 0
  fi

  rm -f /etc/crio/crio.conf.orion.tmp
  systemctl restart crio
}

set +e
set -x

if [ "${engine_type}x" == "2x" ]; then
  revise_containerd
elif [ "${engine_type}x" == "4x" ]; then
  revise_crio
elif [ "${engine_type}x" == "3x" ]; then
  echo "Unimplemented, revise engine_type[k3s] is not implemented,please handle manually"
else
  revise_docker
fi

exit 0
