#!/bin/bash

version=${RUNTIME_VERSION}
cur_dir=$(dirname $(realpath $0))

echo $cur_dir

cat << EOF > $cur_dir/version.txt
Orion Container Runtime,Version: ${version}. Build date: $(date).
MD5 checksums:
bin/orion-container-runtime: $(md5sum $cur_dir/bin/orion-container-runtime |awk '{print $1}')
bin/orion-container-toolkit: $(md5sum $cur_dir/bin/orion-container-toolkit |awk '{print $1}')
bin/orion-mlu-env-setup: $(md5sum $cur_dir/bin/orion-mlu-env-setup |awk '{print $1}')
bin/nvidia-container-cli: $(md5sum $cur_dir/bin/nvidia-container-cli |awk '{print $1}')
lib/libnvidia-container.so.1: $(md5sum $cur_dir/lib/libnvidia-container.so.1 |awk '{print $1}')
EOF