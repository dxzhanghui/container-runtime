#! /bin/bash
set -ex

SHELL_FOLDER=$(cd "$(dirname "$0")";pwd)
cd $SHELL_FOLDER/..
version=$1
if [ -z $version ];then
  echo "Must input version."
  exit 1
fi

make binaries
cp -r orion/ orion-runtime-$version/
echo "密码是Orion@2021"
ssh-copy-id yuanmingmin@10.12.100.50
scp yuanmingmin@10.12.100.50:/shared_mnt/orion-env-setup/latest/* orion-runtime-$version/bin/
rm -vrf orion-runtime-$version/build_orion.sh
rm -vrf orion-runtime-$version/build_orion_docker.sh
rm -vrf orion-runtime-$version/docker
cat << EOF >> orion-runtime-$version/version.txt
Orion Container Runtime,Version: $version. Build date: $(date).
MD5 checksums:
bin/orion-container-runtime: $(md5sum orion-runtime-$version/bin/orion-container-runtime |awk '{print $1}')
bin/orion-container-toolkit: $(md5sum orion-runtime-$version/bin/orion-container-toolkit |awk '{print $1}')
bin/orion-mlu-env-setup: $(md5sum orion-runtime-$version/bin/orion-mlu-env-setup |awk '{print $1}')
bin/nvidia-container-cli: $(md5sum orion-runtime-$version/bin/nvidia-container-cli |awk '{print $1}')
lib/libnvidia-container.so.1: $(md5sum orion-runtime-$version/lib/libnvidia-container.so.1 |awk '{print $1}')
EOF
chmod 555 orion-runtime-$version/version.txt
tar zcvf orion-runtime-$version.tar.gz orion-runtime-$version/
rm -vrf orion-runtime-$version/

