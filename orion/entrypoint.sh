#! /bin/bash
set -ex

host_path=${HOST_ROOT}
engine_type=${HOST_ENGINE:-"docker"}
config_override=${HOST_CONFIG_OVERRIDE:-"true"}
bin_install_dir=${INSTALL_BIN_DIR:-"/usr/bin"}
raw_install=${INSTALL_WITH_RAW_MODE:-"false"}

if [ -z "${host_path}" ] || [ ! -d "${host_path}" ]; then
   echo "[ERROR] Please run container with -e HOST_ROOT=/host_dir -v /:/host_dir"
   exit 1
fi

rm -rf ${host_path}/opt/orion-runtime/conf
cp --parents -vrf "/opt/orion-runtime" "${host_path}"
echo "[INFO] Successfully copied runtime to ${host_path}"
if [ -n "${ORION_CONTROLLER_TOKEN}" ];then
    # shellcheck disable=SC2016
    export ControllerToken="{\"token\": \"${ORION_CONTROLLER_TOKEN}\"}"
    jq --argjson token "$ControllerToken" '.ORION_CONTROLLER.Token = $token.token' ${host_path}/opt/orion-runtime/conf/orion_runtime.json > ${host_path}/opt/orion-runtime/conf/orion_runtime.json.new
    mv ${host_path}/opt/orion-runtime/conf/orion_runtime.json.new ${host_path}/opt/orion-runtime/conf/orion_runtime.json
fi

echo "[INFO] Starting install orion runtime."
if ! chroot "${host_path}" /bin/bash -c "/opt/orion-runtime/install_orion.sh -e ${engine_type} -o ${config_override} -b ${bin_install_dir} -r ${raw_install} && rm -vrf /opt/orion-runtime"; then
  echo "[ERROR] Install orion runtime failed."
  exit 1
fi
echo "[INFO] Install orion runtime success."

if [ -d "/host-root" ]; then
    echo "listen /host-root/var/log/orion_runtime.log"
    tail -F /host-root/var/log/orion_runtime.log
else
    echo "listen /var/log/orion_runtime.log"
    tail -F /var/log/orion_runtime.log
fi

sleep infinity
