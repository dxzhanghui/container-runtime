# 环境变量说明

## 作用在 orion-container-runtime 容器的环境变量

如下环境变量要在 orion-runtime 容器上设置才生效。

| ID   | 环境变量名              | 默认值                                       | 配置含义                            | 必要性 | 数值类型                                | 相关特性 | 支持模块版本范围          | 备注 |
| :--- | :---------------------- | :------------------------------------------- | :---------------------------------- | :----- | :-------------------------------------- | :------- | :------------------------ | :--- |
|      | `ORION_RUTNIME_VERSION` | -                                            | 指定 orion-container-runtime 版本   | 必要   | 字符串                                  |          | `>= v1.6.4.1`             |      |
|      | `ORION_CLIENT_PATH`     | `/opt/orion/orion_runtime/data/orion-client` | 指定 orion client 的目录            | 否     | 字符串，绝对路径                        |          | `>= v1.6.4.1 && < v1.8.3` |      |
|      | `HOST_ROOT`             |                                              | 指定宿主机 / 路径挂载到容器内的路径 | 必要   | 字符串，绝对路径                        |          | `>= v1.6.4.1`             |      |
|      | `HOST_ENGINE`           | `docker`                                     | 指定宿主机的容器引擎                | 必要   | 字符串，只支持 `docker` 和 `containerd` |          | `>= v1.6.4.1`             |      |
|      | `WAIT_UPDATE`           | -                                            | 安装时是否等待 orion-client-update  | 否     | 字符串，绝对路径                        |          | `>= v1.7.0 && < v1.8.3`   |      |
|      | `WAIT_UPDATE_TIMEOUT`   | -                                            | 指定 nvidia-smi 的路径              | 否     | 字符串，绝对路径                        |          | `>= v1.7.0 && < v1.8.3`   |      |

## 作用在业务容器的环境变量

如下环境变量需要在启动的业务容器上设置才能生效。

| ID   | 环境变量名                   | 默认值 | 配置含义                                                                     | 必要性 | 数值类型                                           | 相关特性 | 支持模块版本范围 | 备注                                                                                                   |
| :--- | :--------------------------- | :----- | :--------------------------------------------------------------------------- | :----- | :------------------------------------------------- | :------- | :--------------- | :----------------------------------------------------------------------------------------------------- |
|      | `ORION_DEVICE_ENABLE`        | -      | 是否启用 orion                                                               | 否     | 数值（0，1，2，3）                                 |          | `>= v1.6.4.1`    | 从 `v1.7.0` 开始支持 0~3                                                                               |
|      | `ORION_CUDA_VERSION`         | -      | 传递给 orion-env-setup 用于指定 cuda 版本                                    | 否     | 字符串，只支持两位版本号，即 11.1，而不支持 11.1.3 |          | `>= v1.6.4.1`    |                                                                                                        |
|      | `ORION_RECOVER_ENABLE`       | `0`    | 是否启用 recover 操作                                                        | 否     | 数值（0，1）                                       |          | `>= v1.7.0`      |                                                                                                        |
|      | `ORION_DRIVER_ONLY`          | -      | 是否启用 driver-only 模式                                                    | 否     | 数值（0，1），布尔（true，false）                  |          | `>= v1.7.0`      | 从 `v1.8.0` 开始，启用时（1 或者 true），将通过挂载宿主机的驱动实现，不再执行 orion-env-setup 准备环境 |
|      | `ORION_EXCLUDE_PATH`         | -      | 传递给 orion-env-setup 用于排除搜索的路径                                    | 否     | 字符串，多个路径时用逗号分割                       |          | `>= 1.7.0`       |                                                                                                        |
|      | `ORION_NCCL_VERSION`         | -      | 传递给 orion-env-setup 用于指定 nccl 版本                                    | 否     | 字符串，只支持 default 和 2.4.8                    |          | `>= v1.7.0`      |                                                                                                        |
|      | `ORION_SIM_NVSMI`            | -      | 是否用 orion-nv-smi 创建为 nvidia-smi 的软链                                 | 否     | 数值（0，1）                                       |          | `>= v1.7.0`      |                                                                                                        |
|      | `ORION_SIM_NVSMI_FORCE`      | -      | 是否强制用 orion-nv-smi 创建为 nvidia-smi 的软链                             | 否     | 数值（0，1）                                       |          | `>= v1.7.0`      |                                                                                                        |
|      | `ORION_SIM_NVSMI_ORPATH`     | -      | 指定 orion-nv-smi 的路径                                                     | 否     | 字符串，绝对路径                                   |          | `>= v1.7.0`      |                                                                                                        |
|      | `ORION_SIM_NVSMI_NVPATH`     | -      | 指定 nvidia-smi 的路径                                                       | 否     | 字符串，绝对路径                                   |          | `>= v1.7.0`      |                                                                                                        |
|      | `ORION_DRIVER_CAPABILITIES`  | -      | 在 `driver-only` 模式下，根据传递的能力决定是否要创建 `video` 部分类库的软链 | 否     | 字符串，支持设置 `video`                           |          | `>=v1.8.0`       | 从 `v1.8.3` 开始该部分类库会被跳过                                                                     |
|      | `ORION_ENVSETUP_DRIVER_ONLY` | -      | 是否强制走 `orion-env-setup` 的 `driver-only` 模式                           | 否     | 数值（0，1）                                       |          | `>=1.8.3`        |                                                                                                        |

如下环境变量是原生 nvidia-container-runtime 支持的环境变量，详情请查看 [README.md#Environment-variables](../README.md#Environment-variables)

| 环境变量名                   |
| :--------------------------- |
| `NVIDIA_VISIBLE_DEVICES`     |
| `NVIDIA_MIG_CONFIG_DEVICES`  |
| `NVIDIA_MIG_MONITOR_DEVICES` |
| `NVIDIA_DRIVER_CAPABILITIES` |
| `NVIDIA_REQUIRE_*`           |
| `NVIDIA_DISABLE_REQUIRE`     |
| `NVIDIA_REQUIRE_CUDA`        |
| `CUDA_VERSION`               |


## 参数解释

### 1. ORION_DEVICE_ENABLE 参数说明

| ORION_DEVICE_ENABLE | CUDA  | Neuware |
| :-----------------: | :---: | :-----: |
|          0          |   n   |    n    |
|          1          |   y   |    y    |
|          2          |   y   |    n    |
|          3          |   n   |    y    |

#### 1.1. 详细说明

- `0` 或者不设置这个环境变量: orion-container-runtime 什么都不做，继续以 runc 运行容器；
- `1`: 处理逻辑如下：
  - 首先如果设置了 `ORION_CUDA_VERSION` ，则调用 `orion-env-setup -execute -cuda-version ${ORION_CUDA_VERSION}`，这会搜索用户容器中的所有 CUDA 类库
    - 如果搜索不到，就返回错误码 2，然后在 prestart hook 中通过拼接安装包名的方式，调用 `install-client-${ORION_CUDA_VERSION}` 直接安装 orion-client；
    - 如果搜到，就将对应的类库用软链替换掉；
  - 如果设置了 `ORION_NEUWARE_VERSION`，则调用 `orion-env-setup -execute -neuware-version ${ORION_NEUWARE_VERSON}`，这会用给定的版本直接调用 `install-client-${ORION_NEUWARE_VERSION}` 进行安装；
  - 如果以上两个参数都没设置，则是直接调用 `orion-env-setup -execute`，完全自动的模式，首先搜索用户容器中是否有 CUDA 类库，如果找到就执行软链替换的那套逻辑，如果找不到，就再尝试查找一下 Nueware 类库，此时如果找到，就执行 MLU 版 orion client 的安装逻辑，如果也找不到，就返回错误码 2，容器会运行失败（为了和原有处理方式保持一致）
- `2`: 只执行 CUDA 相关逻辑
- `3`: 只执行 Neuware 相关逻辑

### 2. ORION_RECOVER_ENABLE

只支持 `0` 和 `1` ，当为 `1` 时，表示启用 `orion-env-setup` 的 `recover` 功能，在 `prestart` Hook 中会将设置 `-skip-backup=false` 使得备份功能启用，而在 `poststop` Hook 中执行 `recover` 将容器环境恢复；

### 3. ORION_EXCLUDE_PATH

支持透传排除的路径给到 `orion-env-setup` 的 `-exclude-path` 参数，要求必须是逗号分隔的绝对路径。

### 4. ORION_DRIVER_ONLY

1. 在 v1.8.0（不含）以前是透传给 `orion-env-setup` 的 `-driver-only` 参数。`1` 和 `true` 统一视为 `true`，而 `0` 和 `false` 则视为 `false` ，每个容器所使用的类库文件都是独立的；
2. 在 v1.8.0（含）按照“挂载模式”实现，即将所需的驱动，类库直接从宿主机挂载到容器中，在不升级 client 的前提下，同一个节点的容器使用的类库是一样的。

### 5. ORION_NCCL_VERSION

透传给 `orion-env-setup` 的 `-nccl-version` 参数，支持的值为 `default` 和 `2.4.8`。

> 指定 NCCL 的版本。

### 6. ORION_SIM_NVSMI

允许的值为 `1` - 启用 和 `0` - 禁用, 默认值为 `1`

当启用时，将为 `orion-nv-smi` 创建一个软链。

- 软链的源地址可以通过 `ORION_SIM_NVSMI_ORPATH` 指定，默认值为 `/usr/bin/orion-nv-smi`；
- 软链的目标地址可以通过 `ORION_SIM_NVSMI_NVPATH` 指定，默认为 `/usr/bin/nvidia-smi`；
- 默认情况下，如果目标地址文件存在，会跳过执行，如果指定 `ORION_SIM_NVSMI_FORCE=1`，则会删除这个文件，然后创建软链。若删除失败，则记录日志，不做处理。

### 7. ORION_DISABLE_AUTO_INSTALL

当设置该环境变量时（有名字即可，不关心值），跳过使用 `orion-env-setup` 初始化环境的操作。

### 8. ORION_ENVSETUP_DRIVER_ONLY

当设置时，强制走 `orion-env-setup` 的 driver-only 模式。此时 `ORION_RECOVER_ENABLE` 参数被忽略，强制开启备份；
