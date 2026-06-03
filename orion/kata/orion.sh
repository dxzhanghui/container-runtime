#!/bin/sh

set -e

echo "install orion_map.ko"
insmod /usr/lib/modules_load/*

export LD_LIBRARY_PATH=/run/kata-containers/shared/containers/sandbox-mounts

logpath=""
while true; do
    sleep 0.1
    if [ -d "/run/kata-containers/shared/containers" ]; then
        logpath=$(find /run/kata-containers/shared/containers -maxdepth 1 -name "*-orion_aux_logs")
        if [ "$logpath" != "" ] && [ -d "$logpath" ]; then
            break
        fi
    fi
done

/run/kata-containers/shared/containers/sandbox-mounts/orion_aux -l ORION_DEBUG -o "$logpath/orion_aux.log"
