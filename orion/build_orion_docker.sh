#! /bin/bash
set -ex

SHELL_FOLDER=$(cd "$(dirname "$0")";pwd)
cd $SHELL_FOLDER/
version=$1
if [ -z $version ];then
  echo "Must input version."
  exit 1
fi
bash -x build_orion.sh $version
docker build -t orion-runtime:$version .
docker save orion-runtime:$version > ../../orion-runtime-image.tar.gz
rm -vrf orion-runtime*.tar.gz
