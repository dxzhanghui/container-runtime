# Hook 说明

## 1. prestart Hook 的行为

1. 修改 `/var/tmp/orion` 目录的权限为 `777`；
2. 生成 `/orion_executed` 标识文件；
3. 启用 driver-only 模式时，准备其所需的挂载文件，并生成软链；
4. 启用 driver-only 模式时，如果检测到镜像里有 orion 的类库文件，则放弃按该模式执行挂载和软链；
5. 不启用 driver-only 模式时，拷贝 `orion-env-setup`，`orion-get-cuda-version`，`orion-mlu-env-setup` 文件，并视 `ORION_DEVICE_ENABLE` 的值初始化不同的运行环境；

## 2. poststop Hook 的清理行为

1. 删除 orion-* 二进制文件；
2. 从各个 `bashrc` 或者 `profile` 文件中 unset 掉 `LD_LIBRARY_PATH`；
3. 删除 `/orion_executed`， `/etc/profile.d/orion.sh`，以及 `/orion_env.flag` 和 source 它的地方（`/etc/bashrc`，`/etc/bash.bashrc`，`/etc/profile`，以及家目录下的 `.bashrc`）；
4. 根据 `ORION_RECOVER_ENABLE` 决定是否调用 `orion-env-setup -recover` 操作。

## 3. 方便检查的内容

1. `orion-container-runtime` 的日志均写入到宿主机的 `/var/log/orion_runtime.log`；
2. `orion-env-setup` 执行 CUDA 软链替换的逻辑时，会生成日志写入到 `/.last_setup.log` 中，可以通过 `orion-env-setup -last-log` 参数查看；
3. `/orion_executed` 标识文件；
4. `/orion_env.flag` (v1.8.2) 和 `/etc/profile.d/orion.sh` (v1.8.3) 环境变量文件；
5. `orion-smi` 等二进制工具；
