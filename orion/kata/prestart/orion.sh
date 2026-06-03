#!/bin/sh

set -e

ocispec=$(cat -)

echo "$ocispec" | /run/kata-containers/shared/containers/sandbox-mounts/orion-container-toolkit katahook
