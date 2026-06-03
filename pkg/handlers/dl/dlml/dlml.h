/*
   Copyright 2023    Denglin Technology Inc., All rights reserved

   THIS SOFTWARE IS DISTRIBUTED "AS IS", WITHOUT EXPRESS OR
   IMPLIED WARRANTIES AND CONDITIONS OF ANY KIND
*/

#ifndef DLML_H_
#define DLML_H_

#ifdef __cplusplus
extern "C" {
#endif

#if defined(__GNUC__) || defined(__clang__)
#ifdef DLML_DLL_EXPORT
#define DLML_API __attribute__((visibility("default")))
#else
#define DLML_API
#endif
#elif defined(_MSC_VER)
#ifdef DLML_DLL_EXPORT
#define DLML_API __declspec(dllexport)
#else
#define DLML_API __declspec(dllimport)
#endif
#else
#error "Platform not supported"
#endif

#define DLML_API_VERSION 1
#define DLML_API_VERSION_STR "1"

#define NVML_API_VERSION 11
#define NVML_API_VERSION_STR "11.0"

//! Max cluster number
#define NVML_MAX_CLUSTER_NUMBER 4
//! Max vfunc (ie, MIG instance) number
#define NVML_MAX_VFUNC_NUMBER 4

typedef struct nvmlDevice_st *nvmlDevice_t;

#define NVML_VALUE_NOT_AVAILABLE (-1)

#define NVML_DEVICE_PCI_BUS_ID_BUFFER_SIZE 32
#define NVML_DEVICE_PCI_BUS_ID_BUFFER_V2_SIZE 16

#define NVML_DEVICE_PCI_BUS_ID_LEGACY_FMT "%04X:%02X:%02X.0"
#define NVML_DEVICE_PCI_BUS_ID_FMT "%08X:%02X:%02X.0"

typedef struct nvmlPciInfo_st {
  unsigned int domain;
  unsigned int bus;
  unsigned int device;
  unsigned int pciDeviceId;
  unsigned int pciSubSystemId;

  char busId[NVML_DEVICE_PCI_BUS_ID_BUFFER_SIZE];
  char busIdLegacy[NVML_DEVICE_PCI_BUS_ID_BUFFER_V2_SIZE];
} nvmlPciInfo_t;

typedef struct nvmlEccErrorCounts_st {
  unsigned long long l1Cache;
  unsigned long long l2Cache;
  unsigned long long deviceMemory;
  unsigned long long registerFile;
} nvmlEccErrorCounts_t;

typedef struct nvmlUtilization_st {
  unsigned int gpu;
  unsigned int memory;
} nvmlUtilization_t;

typedef struct nvmlMemory_st {
  unsigned long long total;
  unsigned long long free;
  unsigned long long used;

  unsigned long long clusterUsed[NVML_MAX_CLUSTER_NUMBER];
} nvmlMemory_t;

typedef struct nvmlBAR1Memory_st {
  unsigned long long bar1Total;
  unsigned long long bar1Free;
  unsigned long long bar1Used;
} nvmlBAR1Memory_t;

typedef struct nvmlProcessInfo_st {
  unsigned int pid;
  unsigned int task_id;
  unsigned long long usedGpuMemory;

  unsigned long long clusterUsedGpuMemory[NVML_MAX_CLUSTER_NUMBER];

  unsigned int gpuInstanceId;
  unsigned int computeInstanceId;
} nvmlProcessInfo_t;

typedef struct nvmlDeviceAttributes_st {
  unsigned int multiprocessorCount;
  unsigned int sharedCopyEngineCount;
  unsigned int sharedDecoderCount;
  unsigned int sharedEncoderCount;
  unsigned int sharedJpegCount;
  unsigned int sharedOfaCount;
  unsigned int gpuInstanceSliceCount;
  unsigned int computeInstanceSliceCount;
  unsigned long long memorySizeMB;
} nvmlDeviceAttributes_t;

typedef struct nvmlRowRemapperHistogramValues_st {
  unsigned int max;
  unsigned int high;
  unsigned int partial;
  unsigned int low;
  unsigned int none;
} nvmlRowRemapperHistogramValues_t;

typedef enum nvmlBridgeChipType_enum {
  NVML_BRIDGE_CHIP_PLX = 0,
  NVML_BRIDGE_CHIP_BRO4 = 1
} nvmlBridgeChipType_t;

typedef enum nvmlGpuLevel_enum {
  NVML_TOPOLOGY_INTERNAL = 0,
  NVML_TOPOLOGY_SINGLE = 10,
  NVML_TOPOLOGY_MULTIPLE = 20,
  NVML_TOPOLOGY_HOSTBRIDGE = 30,
  NVML_TOPOLOGY_NODE = 40,
  NVML_TOPOLOGY_CPU = NVML_TOPOLOGY_NODE,
  NVML_TOPOLOGY_SYSTEM = 50,
} nvmlGpuTopologyLevel_t;

typedef enum nvmlGpuP2PStatus_enum {
  NVML_P2P_STATUS_OK = 0,
  NVML_P2P_STATUS_CHIPSET_NOT_SUPPORED,
  NVML_P2P_STATUS_GPU_NOT_SUPPORTED,
  NVML_P2P_STATUS_IOH_TOPOLOGY_NOT_SUPPORTED,
  NVML_P2P_STATUS_DISABLED_BY_REGKEY,
  NVML_P2P_STATUS_NOT_SUPPORTED,
  NVML_P2P_STATUS_UNKNOWN
} nvmlGpuP2PStatus_t;

typedef enum nvmlGpuP2PCapsIndex_enum {
  NVML_P2P_CAPS_INDEX_READ = 0,
  NVML_P2P_CAPS_INDEX_WRITE,
  NVML_P2P_CAPS_INDEX_RESERVED0,
  NVML_P2P_CAPS_INDEX_ATOMICS,
  NVML_P2P_CAPS_INDEX_PROP,
  NVML_P2P_CAPS_INDEX_UNKNOWN
} nvmlGpuP2PCapsIndex_t;

#define NVML_MAX_PHYSICAL_BRIDGE (128)

typedef struct nvmlBridgeChipInfo_st {
  nvmlBridgeChipType_t type;
  unsigned int fwVersion;
} nvmlBridgeChipInfo_t;

typedef struct nvmlBridgeChipHierarchy_st {
  unsigned char bridgeCount;

  nvmlBridgeChipInfo_t bridgeChipInfo[NVML_MAX_PHYSICAL_BRIDGE];
} nvmlBridgeChipHierarchy_t;

typedef enum nvmlSamplingType_enum {
  NVML_TOTAL_POWER_SAMPLES = 0,
  NVML_GPU_UTILIZATION_SAMPLES = 1,
  NVML_MEMORY_UTILIZATION_SAMPLES = 2,
  NVML_ENC_UTILIZATION_SAMPLES = 3,
  NVML_DEC_UTILIZATION_SAMPLES = 4,
  NVML_PROCESSOR_CLK_SAMPLES = 5,
  NVML_MEMORY_CLK_SAMPLES = 6,

  NVML_SAMPLINGTYPE_COUNT
} nvmlSamplingType_t;

typedef struct nvmlProcessUtilizationSample_st {
  unsigned int pid;
  unsigned long long timeStamp;
  unsigned int smUtil;
  unsigned int memUtil;

  // denglin extended
  unsigned int encUtil[8];
  unsigned int decUtil[16];
  // jpeg decoder and encoder is share one jpu.
  unsigned int jpuUtil[16];
} nvmlProcessUtilizationSample_t;

typedef enum nvmlPcieUtilCounter_enum {
  NVML_PCIE_UTIL_TX_BYTES = 0,
  NVML_PCIE_UTIL_RX_BYTES = 1,

  NVML_PCIE_UTIL_COUNT
} nvmlPcieUtilCounter_t;

typedef enum nvmlValueType_enum {
  NVML_VALUE_TYPE_DOUBLE = 0,
  NVML_VALUE_TYPE_UNSIGNED_INT = 1,
  NVML_VALUE_TYPE_UNSIGNED_LONG = 2,
  NVML_VALUE_TYPE_UNSIGNED_LONG_LONG = 3,
  NVML_VALUE_TYPE_SIGNED_LONG_LONG = 4,

  NVML_VALUE_TYPE_COUNT
} nvmlValueType_t;

typedef union nvmlValue_st {
  double dVal;
  unsigned int uiVal;
  unsigned long ulVal;
  unsigned long long ullVal;
  signed long long sllVal;
} nvmlValue_t;

typedef struct nvmlSample_st {
  unsigned long long timeStamp;
  nvmlValue_t sampleValue;
} nvmlSample_t;

typedef enum nvmlPerfPolicyType_enum {
  NVML_PERF_POLICY_POWER = 0,
  NVML_PERF_POLICY_THERMAL = 1,
  NVML_PERF_POLICY_SYNC_BOOST = 2,
  NVML_PERF_POLICY_BOARD_LIMIT = 3,
  NVML_PERF_POLICY_LOW_UTILIZATION = 4,
  NVML_PERF_POLICY_RELIABILITY = 5,

  NVML_PERF_POLICY_TOTAL_APP_CLOCKS = 10,
  NVML_PERF_POLICY_TOTAL_BASE_CLOCKS = 11,

  NVML_PERF_POLICY_COUNT
} nvmlPerfPolicyType_t;

typedef struct nvmlViolationTime_st {
  unsigned long long referenceTime;
  unsigned long long violationTime;
} nvmlViolationTime_t;

//! Struct to hold cluster remap states
typedef struct nvmlClusterRemap_st {
  struct {
    unsigned int clusterId[NVML_MAX_CLUSTER_NUMBER];
    unsigned int clusterCount;
  } vFunc[NVML_MAX_VFUNC_NUMBER];

  unsigned int vFuncCount;
} nvmlClusterRemap_t;

typedef enum nvmlEnableState_enum {
  NVML_FEATURE_DISABLED = 0,
  NVML_FEATURE_ENABLED = 1
} nvmlEnableState_t;

#define nvmlFlagDefault 0x00
#define nvmlFlagForce 0x01

typedef enum nvmlBrandType_enum {
  NVML_BRAND_UNKNOWN = 0,
  NVML_BRAND_DLI = 1,
  NVML_BRAND_DLIv2 = 2,

  NVML_BRAND_COUNT
} nvmlBrandType_t;

typedef enum nvmlTemperatureThresholds_enum {
  NVML_TEMPERATURE_THRESHOLD_SHUTDOWN = 0,

  NVML_TEMPERATURE_THRESHOLD_SLOWDOWN = 1,
  NVML_TEMPERATURE_THRESHOLD_MEM_MAX = 2,
  NVML_TEMPERATURE_THRESHOLD_GPU_MAX = 3,

  NVML_TEMPERATURE_THRESHOLD_COUNT
} nvmlTemperatureThresholds_t;

typedef enum nvmlTemperatureSensors_enum {
  NVML_TEMPERATURE_GPU = 0,

  NVML_TEMPERATURE_MEM = 1,

  NVML_TEMPERATURE_COUNT
} nvmlTemperatureSensors_t;

typedef enum nvmlComputeMode_enum {
  NVML_COMPUTEMODE_DEFAULT = 0,
  NVML_COMPUTEMODE_EXCLUSIVE_THREAD = 1,
  NVML_COMPUTEMODE_PROHIBITED = 2,
  NVML_COMPUTEMODE_EXCLUSIVE_PROCESS = 3,

  NVML_COMPUTEMODE_COUNT
} nvmlComputeMode_t;

#define nvmlEccBitType_t nvmlMemoryErrorType_t

#define NVML_SINGLE_BIT_ECC NVML_MEMORY_ERROR_TYPE_CORRECTED

#define NVML_DOUBLE_BIT_ECC NVML_MEMORY_ERROR_TYPE_UNCORRECTED

typedef enum nvmlMemoryErrorType_enum {
  NVML_MEMORY_ERROR_TYPE_CORRECTED = 0,
  NVML_MEMORY_ERROR_TYPE_UNCORRECTED = 1,

  NVML_MEMORY_ERROR_TYPE_COUNT
} nvmlMemoryErrorType_t;

typedef enum nvmlEccCounterType_enum {
  NVML_VOLATILE_ECC = 0,
  NVML_AGGREGATE_ECC = 1,

  NVML_ECC_COUNTER_TYPE_COUNT
} nvmlEccCounterType_t;

typedef enum nvmlClockType_enum {
  NVML_CLOCK_CU = 0,
  NVML_CLOCK_TU = 1,
  NVML_CLOCK_MEM = 2,
  NVML_CLOCK_VIDEO = 3,
  NVML_CLOCK_JPEG = 4,
  NVML_CLOCK_FE = 5,
  NVML_CLOCK_COUNT
} nvmlClockType_t;

typedef enum nvmlClockId_enum {
  NVML_CLOCK_ID_CURRENT = 0,
  NVML_CLOCK_ID_MAX = 1,
  NVML_CLOCK_ID_DEFAULT = 2,
  NVML_CLOCK_ID_BOOST_MAX = 3,
  NVML_CLOCK_ID_COUNT
} nvmlClockId_t;

typedef enum nvmlPStates_enum {
  NVML_PSTATE_0 = 0,
  NVML_PSTATE_1 = 1,
  NVML_PSTATE_2 = 2,
  NVML_PSTATE_3 = 3,
  NVML_PSTATE_4 = 4,
  NVML_PSTATE_5 = 5,
  NVML_PSTATE_6 = 6,
  NVML_PSTATE_7 = 7,
  NVML_PSTATE_8 = 8,
  NVML_PSTATE_9 = 9,
  NVML_PSTATE_10 = 10,
  NVML_PSTATE_11 = 11,
  NVML_PSTATE_12 = 12,
  NVML_PSTATE_13 = 13,
  NVML_PSTATE_14 = 14,
  NVML_PSTATE_15 = 15,
  NVML_PSTATE_UNKNOWN = 32
} nvmlPstates_t;

typedef enum nvmlGom_enum {
  NVML_GOM_ALL_ON = 0,

  NVML_GOM_COMPUTE = 1,

  NVML_GOM_LOW_DP = 2
} nvmlGpuOperationMode_t;

typedef enum nvmlInforomObject_enum {
  NVML_INFOROM_OEM = 0,
  NVML_INFOROM_ECC = 1,
  NVML_INFOROM_POWER = 2,

  NVML_INFOROM_COUNT
} nvmlInforomObject_t;

typedef enum nvmlReturn_enum {
  NVML_SUCCESS = 0,
  NVML_ERROR_UNINITIALIZED = 1,
  NVML_ERROR_INVALID_ARGUMENT = 2,
  NVML_ERROR_NOT_SUPPORTED = 3,
  NVML_ERROR_NO_PERMISSION = 4,
  NVML_ERROR_ALREADY_INITIALIZED = 5,
  NVML_ERROR_NOT_FOUND = 6,
  NVML_ERROR_INSUFFICIENT_SIZE = 7,
  NVML_ERROR_INSUFFICIENT_POWER = 8,
  NVML_ERROR_DRIVER_NOT_LOADED = 9,
  NVML_ERROR_TIMEOUT = 10,
  NVML_ERROR_IRQ_ISSUE = 11,
  NVML_ERROR_LIBRARY_NOT_FOUND = 12,
  NVML_ERROR_FUNCTION_NOT_FOUND = 13,
  NVML_ERROR_CORRUPTED_INFOROM = 14,
  NVML_ERROR_GPU_IS_LOST = 15,
  NVML_ERROR_RESET_REQUIRED = 16,
  NVML_ERROR_OPERATING_SYSTEM = 17,
  NVML_ERROR_LIB_RM_VERSION_MISMATCH = 18,
  NVML_ERROR_IN_USE = 19,
  NVML_ERROR_MEMORY = 20,
  NVML_ERROR_NO_DATA = 21,
  NVML_ERROR_VGPU_ECC_NOT_SUPPORTED = 22,
  NVML_ERROR_INSUFFICIENT_RESOURCES = 23,
  NVML_ERROR_UNKNOWN = 999
} nvmlReturn_t;

typedef enum nvmlMemoryLocation_enum {
  NVML_MEMORY_LOCATION_L1_CACHE = 0,
  NVML_MEMORY_LOCATION_L2_CACHE = 1,
  NVML_MEMORY_LOCATION_DRAM = 2,
  NVML_MEMORY_LOCATION_DEVICE_MEMORY = 2,
  NVML_MEMORY_LOCATION_REGISTER_FILE = 3,
  NVML_MEMORY_LOCATION_TEXTURE_MEMORY = 4,
  NVML_MEMORY_LOCATION_TEXTURE_SHM = 5,
  NVML_MEMORY_LOCATION_CBU = 6,
  NVML_MEMORY_LOCATION_SRAM = 7,

  NVML_MEMORY_LOCATION_COUNT
} nvmlMemoryLocation_t;

typedef enum nvmlPageRetirementCause_enum {
  NVML_PAGE_RETIREMENT_CAUSE_MULTIPLE_SINGLE_BIT_ECC_ERRORS = 0,
  NVML_PAGE_RETIREMENT_CAUSE_DOUBLE_BIT_ECC_ERROR = 1,

  NVML_PAGE_RETIREMENT_CAUSE_COUNT
} nvmlPageRetirementCause_t;

typedef enum nvmlRestrictedAPI_enum {
  NVML_RESTRICTED_API_SET_APPLICATION_CLOCKS = 0,

  NVML_RESTRICTED_API_SET_AUTO_BOOSTED_CLOCKS = 1,

  NVML_RESTRICTED_API_COUNT
} nvmlRestrictedAPI_t;

#define NVML_DEVICE_ARCH_DLI 1
#define NVML_DEVICE_ARCH_TAISHAN 2
#define NVML_DEVICE_ARCH_EMEI 3

typedef unsigned int nvmlDeviceArchitecture_t;

#define NVML_FI_DEV_ECC_CURRENT 1
#define NVML_FI_DEV_ECC_PENDING 2

#define NVML_FI_DEV_ECC_SBE_VOL_TOTAL 3
#define NVML_FI_DEV_ECC_DBE_VOL_TOTAL 4
#define NVML_FI_DEV_ECC_SBE_AGG_TOTAL 5
#define NVML_FI_DEV_ECC_DBE_AGG_TOTAL 6

#define NVML_FI_DEV_ECC_SBE_VOL_L1 7
#define NVML_FI_DEV_ECC_DBE_VOL_L1 8
#define NVML_FI_DEV_ECC_SBE_VOL_L2 9
#define NVML_FI_DEV_ECC_DBE_VOL_L2 10
#define NVML_FI_DEV_ECC_SBE_VOL_DEV 11
#define NVML_FI_DEV_ECC_DBE_VOL_DEV 12
#define NVML_FI_DEV_ECC_SBE_VOL_REG 13
#define NVML_FI_DEV_ECC_DBE_VOL_REG 14
#define NVML_FI_DEV_ECC_SBE_VOL_TEX 15
#define NVML_FI_DEV_ECC_DBE_VOL_TEX 16
#define NVML_FI_DEV_ECC_DBE_VOL_CBU 17
#define NVML_FI_DEV_ECC_SBE_AGG_L1 18
#define NVML_FI_DEV_ECC_DBE_AGG_L1 19
#define NVML_FI_DEV_ECC_SBE_AGG_L2 20
#define NVML_FI_DEV_ECC_DBE_AGG_L2 21
#define NVML_FI_DEV_ECC_SBE_AGG_DEV 22
#define NVML_FI_DEV_ECC_DBE_AGG_DEV 23
#define NVML_FI_DEV_ECC_SBE_AGG_REG 24
#define NVML_FI_DEV_ECC_DBE_AGG_REG 25
#define NVML_FI_DEV_ECC_SBE_AGG_TEX 26
#define NVML_FI_DEV_ECC_DBE_AGG_TEX 27
#define NVML_FI_DEV_ECC_DBE_AGG_CBU 28

#define NVML_FI_DEV_RETIRED_SBE 29
#define NVML_FI_DEV_RETIRED_DBE 30
#define NVML_FI_DEV_RETIRED_PENDING 31

#define NVML_FI_DEV_PERF_POLICY_POWER 74
#define NVML_FI_DEV_PERF_POLICY_THERMAL 75
#define NVML_FI_DEV_PERF_POLICY_SYNC_BOOST 76
#define NVML_FI_DEV_PERF_POLICY_BOARD_LIMIT 77
#define NVML_FI_DEV_PERF_POLICY_LOW_UTILIZATION 78
#define NVML_FI_DEV_PERF_POLICY_RELIABILITY 79
#define NVML_FI_DEV_PERF_POLICY_TOTAL_APP_CLOCKS 80
#define NVML_FI_DEV_PERF_POLICY_TOTAL_BASE_CLOCKS 81

#define NVML_FI_DEV_MEMORY_TEMP 82

#define NVML_FI_DEV_TOTAL_ENERGY_CONSUMPTION 83

#define NVML_FI_DEV_RETIRED_PENDING_SBE 92
#define NVML_FI_DEV_RETIRED_PENDING_DBE 93

#define NVML_FI_DEV_PCIE_REPLAY_COUNTER 94
#define NVML_FI_DEV_PCIE_REPLAY_ROLLOVER_COUNTER 95

#define NVML_FI_MAX 96

typedef struct nvmlFieldValue_st {
  unsigned int fieldId;
  unsigned int scopeId;
  long long timestamp;
  long long latencyUsec;
  nvmlValueType_t valueType;
  nvmlReturn_t nvmlReturn;
  nvmlValue_t value;
} nvmlFieldValue_t;

/* denglin XID define */
#define NVML_XID_RECOVER 0
#define NVML_XID_GPU_STOPPED_PROCESSING 1
#define NVML_XID_HOST_MMU_PAGE_FAULT 2
#define NVML_XID_DEVICE_MMU_PAGE_FAULT 3
#define NVML_XID_CORE_EXCEPTION 4
#define NVML_XID_VIDEO_EXCEPTION 5
#define NVML_XID_JPEG_EXCEPTION 6
#define NVML_XID_PCIE_BUS_ERROR 7
#define NVML_XID_GPU_LOST 8
#define NVML_XID_FIRMWARE_ERROR 9
#define NVML_XID_AUX_POWER_NOT_CONNECTED 10
#define NVML_XID_THERMAL_FAULT 11
#define NVML_XID_POWER_FAULT 12

typedef struct nvmlEventSet_st *nvmlEventSet_t;

#define nvmlEventTypeSingleBitEccError 0x0000000000000001LL

#define nvmlEventTypeDoubleBitEccError 0x0000000000000002LL

#define nvmlEventTypePState 0x0000000000000004LL

#define nvmlEventTypeXidCriticalError 0x0000000000000008LL

#define nvmlEventTypeClock 0x0000000000000010LL

#define nvmlEventTypePowerSourceChange 0x0000000000000080LL

#define nvmlEventMigConfigChange 0x0000000000000100LL

#define nvmlEventTypeNone 0x0000000000000000LL

#define nvmlEventTypeAll                                                       \
  (nvmlEventTypeNone | nvmlEventTypeSingleBitEccError |                        \
   nvmlEventTypeDoubleBitEccError | nvmlEventTypePState | nvmlEventTypeClock | \
   nvmlEventTypeXidCriticalError | nvmlEventTypePowerSourceChange |            \
   nvmlEventMigConfigChange)

typedef struct nvmlEventData_st {
  nvmlDevice_t device;
  unsigned long long eventType;
  unsigned long long eventData;

  unsigned int gpuInstanceId;

  unsigned int computeInstanceId;
} nvmlEventData_t;

#define nvmlClocksThrottleReasonGpuIdle 0x0000000000000001LL

#define nvmlClocksThrottleReasonApplicationsClocksSetting 0x0000000000000002LL

#define nvmlClocksThrottleReasonUserDefinedClocks \
  nvmlClocksThrottleReasonApplicationsClocksSetting

#define nvmlClocksThrottleReasonSwPowerCap 0x0000000000000004LL

#define nvmlClocksThrottleReasonHwSlowdown 0x0000000000000008LL

#define nvmlClocksThrottleReasonSyncBoost 0x0000000000000010LL

#define nvmlClocksThrottleReasonSwThermalSlowdown 0x0000000000000020LL

#define nvmlClocksThrottleReasonHwThermalSlowdown 0x0000000000000040LL

#define nvmlClocksThrottleReasonHwPowerBrakeSlowdown 0x0000000000000080LL

#define nvmlClocksThrottleReasonDisplayClockSetting 0x0000000000000100LL

#define nvmlClocksThrottleReasonNone 0x0000000000000000LL

#define nvmlClocksThrottleReasonAll                                          \
  (nvmlClocksThrottleReasonNone | nvmlClocksThrottleReasonGpuIdle |          \
   nvmlClocksThrottleReasonApplicationsClocksSetting |                       \
   nvmlClocksThrottleReasonSwPowerCap | nvmlClocksThrottleReasonHwSlowdown | \
   nvmlClocksThrottleReasonSyncBoost |                                       \
   nvmlClocksThrottleReasonSwThermalSlowdown |                               \
   nvmlClocksThrottleReasonHwThermalSlowdown |                               \
   nvmlClocksThrottleReasonHwPowerBrakeSlowdown |                            \
   nvmlClocksThrottleReasonDisplayClockSetting)

typedef struct nvmlAccountingStats_st {
  unsigned int gpuUtilization;

  unsigned int memoryUtilization;

  unsigned long long maxMemoryUsage;

  unsigned long long time;

  unsigned long long startTime;

  unsigned int isRunning;

  unsigned int reserved[5];
} nvmlAccountingStats_t;

typedef enum nvmlEncoderQueryType_enum {
  NVML_ENCODER_QUERY_H264 = 0,
  NVML_ENCODER_QUERY_HEVC = 1,
} nvmlEncoderType_t;

typedef struct nvmlEncoderSessionInfo_st {
  unsigned int sessionId;
  unsigned int pid;
  nvmlEncoderType_t codecType;
  unsigned int hResolution;
  unsigned int vResolution;
  unsigned int averageFps;
  unsigned int averageLatency;
} nvmlEncoderSessionInfo_t;

typedef enum nvmlFBCSessionType_enum {
  NVML_FBC_SESSION_TYPE_UNKNOWN = 0,
  NVML_FBC_SESSION_TYPE_TOSYS,
  NVML_FBC_SESSION_TYPE_CUDA,
  NVML_FBC_SESSION_TYPE_VID,
  NVML_FBC_SESSION_TYPE_HWENC,
} nvmlFBCSessionType_t;

typedef struct nvmlFBCStats_st {
  unsigned int sessionsCount;
  unsigned int averageFPS;
  unsigned int averageLatency;
} nvmlFBCStats_t;

#define NVML_NVFBC_SESSION_FLAG_DIFFMAP_ENABLED 0x00000001
#define NVML_NVFBC_SESSION_FLAG_CLASSIFICATIONMAP_ENABLED 0x00000002
#define NVML_NVFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_NO_WAIT 0x00000004
#define NVML_NVFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_INFINITE 0x00000008
#define NVML_NVFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_TIMEOUT 0x00000010

typedef struct nvmlFBCSessionInfo_st {
  unsigned int sessionId;
  unsigned int pid;
  unsigned int displayOrdinal;
  nvmlFBCSessionType_t sessionType;
  unsigned int sessionFlags;
  unsigned int hMaxResolution;
  unsigned int vMaxResolution;
  unsigned int hResolution;
  unsigned int vResolution;
  unsigned int averageFPS;
  unsigned int averageLatency;
} nvmlFBCSessionInfo_t;

typedef enum nvmlDetachGpuState_enum {
  NVML_DETACH_GPU_KEEP = 0,
  NVML_DETACH_GPU_REMOVE,
} nvmlDetachGpuState_t;

typedef enum nvmlPcieLinkState_enum {
  NVML_PCIE_LINK_KEEP = 0,
  NVML_PCIE_LINK_SHUT_DOWN,
} nvmlPcieLinkState_t;

#define NVML_INIT_FLAG_NO_GPUS 1
#define NVML_INIT_FLAG_NO_ATTACH 2

nvmlReturn_t DLML_API nvmlInit(void);

nvmlReturn_t DLML_API nvmlInitWithFlags(unsigned int flags);

nvmlReturn_t DLML_API nvmlShutdown(void);

DLML_API const char *nvmlErrorString(nvmlReturn_t result);

#define NVML_DEVICE_INFOROM_VERSION_BUFFER_SIZE 16

#define NVML_DEVICE_UUID_BUFFER_SIZE 80

#define NVML_DEVICE_UUID_V2_BUFFER_SIZE 96

#define NVML_DEVICE_PART_NUMBER_BUFFER_SIZE 80

#define NVML_SYSTEM_DRIVER_VERSION_BUFFER_SIZE 80

#define NVML_SYSTEM_NVML_VERSION_BUFFER_SIZE 80

#define NVML_DEVICE_NAME_BUFFER_SIZE 64

#define NVML_DEVICE_NAME_V2_BUFFER_SIZE 96

#define NVML_DEVICE_SERIAL_BUFFER_SIZE 30

#define NVML_DEVICE_VBIOS_VERSION_BUFFER_SIZE 32

nvmlReturn_t DLML_API nvmlSystemGetDriverVersion(char *version,
                                                 unsigned int length);

nvmlReturn_t DLML_API nvmlSystemGetNVMLVersion(char *version,
                                               unsigned int length);

nvmlReturn_t DLML_API nvmlSystemGetCudaDriverVersion(int *cudaDriverVersion);

nvmlReturn_t DLML_API nvmlSystemGetCudaDriverVersion_v2(int *cudaDriverVersion);

#define NVML_CUDA_DRIVER_VERSION_MAJOR(v) ((v) / 1000)
#define NVML_CUDA_DRIVER_VERSION_MINOR(v) (((v) % 1000) / 10)

nvmlReturn_t DLML_API nvmlSystemGetProcessName(unsigned int pid, char *name,
                                               unsigned int length);

nvmlReturn_t DLML_API nvmlDeviceGetCount(unsigned int *deviceCount);

nvmlReturn_t DLML_API nvmlDeviceGetAttributes(
    nvmlDevice_t device, nvmlDeviceAttributes_t *attributes);

nvmlReturn_t DLML_API nvmlDeviceGetHandleByIndex(unsigned int index,
                                                 nvmlDevice_t *device);

nvmlReturn_t DLML_API nvmlDeviceGetHandleBySerial(const char *serial,
                                                  nvmlDevice_t *device);

nvmlReturn_t DLML_API nvmlDeviceGetHandleByUUID(const char *uuid,
                                                nvmlDevice_t *device);

nvmlReturn_t DLML_API nvmlDeviceGetHandleByPciBusId(const char *pciBusId,
                                                    nvmlDevice_t *device);

nvmlReturn_t DLML_API nvmlDeviceGetName(nvmlDevice_t device, char *name,
                                        unsigned int length);

nvmlReturn_t DLML_API nvmlDeviceGetBrand(nvmlDevice_t device,
                                         nvmlBrandType_t *type);

nvmlReturn_t DLML_API nvmlDeviceGetIndex(nvmlDevice_t device,
                                         unsigned int *index);

nvmlReturn_t DLML_API nvmlDeviceGetSerial(nvmlDevice_t device, char *serial,
                                          unsigned int length);

nvmlReturn_t DLML_API nvmlDeviceGetUUID(nvmlDevice_t device, char *uuid,
                                        unsigned int length);

#define NVML_AFFINITY_SCOPE_NODE 0
#define NVML_AFFINITY_SCOPE_SOCKET 1

typedef unsigned int nvmlAffinityScope_t;

nvmlReturn_t DLML_API nvmlDeviceGetMemoryAffinity(nvmlDevice_t device,
                                                  unsigned int nodeSetSize,
                                                  unsigned long *nodeSet,
                                                  nvmlAffinityScope_t scope);

nvmlReturn_t DLML_API nvmlDeviceGetCpuAffinityWithinScope(
    nvmlDevice_t device, unsigned int cpuSetSize, unsigned long *cpuSet,
    nvmlAffinityScope_t scope);

nvmlReturn_t DLML_API nvmlDeviceGetCpuAffinity(nvmlDevice_t device,
                                               unsigned int cpuSetSize,
                                               unsigned long *cpuSet);

nvmlReturn_t DLML_API nvmlDeviceSetCpuAffinity(nvmlDevice_t device);

nvmlReturn_t DLML_API nvmlDeviceClearCpuAffinity(nvmlDevice_t device);

nvmlReturn_t DLML_API
nvmlDeviceGetTopologyCommonAncestor(nvmlDevice_t device1, nvmlDevice_t device2,
                                    nvmlGpuTopologyLevel_t *pathInfo);

nvmlReturn_t DLML_API nvmlDeviceGetTopologyNearestGpus(
    nvmlDevice_t device, nvmlGpuTopologyLevel_t level, unsigned int *count,
    nvmlDevice_t *deviceArray);

nvmlReturn_t DLML_API nvmlSystemGetTopologyGpuSet(unsigned int cpuNumber,
                                                  unsigned int *count,
                                                  nvmlDevice_t *deviceArray);

nvmlReturn_t DLML_API nvmlDeviceGetP2PStatus(nvmlDevice_t device1,
                                             nvmlDevice_t device2,
                                             nvmlGpuP2PCapsIndex_t p2pIndex,
                                             nvmlGpuP2PStatus_t *p2pStatus);

nvmlReturn_t DLML_API nvmlDeviceGetMinorNumber(nvmlDevice_t device,
                                               unsigned int *minorNumber);

nvmlReturn_t DLML_API nvmlDeviceGetBoardPartNumber(nvmlDevice_t device,
                                                   char *partNumber,
                                                   unsigned int length);

nvmlReturn_t DLML_API nvmlDeviceGetInforomVersion(nvmlDevice_t device,
                                                  nvmlInforomObject_t object,
                                                  char *version,
                                                  unsigned int length);

nvmlReturn_t DLML_API nvmlDeviceGetInforomImageVersion(nvmlDevice_t device,
                                                       char *version,
                                                       unsigned int length);

nvmlReturn_t DLML_API nvmlDeviceGetInforomConfigurationChecksum(
    nvmlDevice_t device, unsigned int *checksum);

nvmlReturn_t DLML_API nvmlDeviceValidateInforom(nvmlDevice_t device);

nvmlReturn_t DLML_API nvmlDeviceGetDisplayMode(nvmlDevice_t device,
                                               nvmlEnableState_t *display);

nvmlReturn_t DLML_API nvmlDeviceGetDisplayActive(nvmlDevice_t device,
                                                 nvmlEnableState_t *isActive);

nvmlReturn_t DLML_API nvmlDeviceGetPersistenceMode(nvmlDevice_t device,
                                                   nvmlEnableState_t *mode);

nvmlReturn_t DLML_API nvmlDeviceGetPciInfo(nvmlDevice_t device,
                                           nvmlPciInfo_t *pci);

nvmlReturn_t DLML_API nvmlDeviceGetMaxPcieLinkGeneration(
    nvmlDevice_t device, unsigned int *maxLinkGen);

nvmlReturn_t DLML_API nvmlDeviceGetMaxPcieLinkWidth(nvmlDevice_t device,
                                                    unsigned int *maxLinkWidth);

nvmlReturn_t DLML_API nvmlDeviceGetCurrPcieLinkGeneration(
    nvmlDevice_t device, unsigned int *currLinkGen);

nvmlReturn_t DLML_API nvmlDeviceGetCurrPcieLinkWidth(
    nvmlDevice_t device, unsigned int *currLinkWidth);

nvmlReturn_t DLML_API nvmlDeviceGetPcieThroughput(nvmlDevice_t device,
                                                  nvmlPcieUtilCounter_t counter,
                                                  unsigned int *value);

nvmlReturn_t DLML_API nvmlDeviceGetPcieReplayCounter(nvmlDevice_t device,
                                                     unsigned int *value);

nvmlReturn_t DLML_API nvmlDeviceGetClockInfo(nvmlDevice_t device,
                                             nvmlClockType_t type,
                                             unsigned int *clock);

nvmlReturn_t DLML_API nvmlDeviceGetMaxClockInfo(nvmlDevice_t device,
                                                nvmlClockType_t type,
                                                unsigned int *clock);

nvmlReturn_t DLML_API nvmlDeviceGetApplicationsClock(nvmlDevice_t device,
                                                     nvmlClockType_t clockType,
                                                     unsigned int *clockMHz);

nvmlReturn_t DLML_API nvmlDeviceGetDefaultApplicationsClock(
    nvmlDevice_t device, nvmlClockType_t clockType, unsigned int *clockMHz);

nvmlReturn_t DLML_API nvmlDeviceResetApplicationsClocks(nvmlDevice_t device);

nvmlReturn_t DLML_API nvmlDeviceGetClock(nvmlDevice_t device,
                                         nvmlClockType_t clockType,
                                         nvmlClockId_t clockId,
                                         unsigned int *clockMHz);

nvmlReturn_t DLML_API nvmlDeviceGetMaxCustomerBoostClock(
    nvmlDevice_t device, nvmlClockType_t clockType, unsigned int *clockMHz);

nvmlReturn_t DLML_API nvmlDeviceGetSupportedMemoryClocks(
    nvmlDevice_t device, unsigned int *count, unsigned int *clocksMHz);

nvmlReturn_t DLML_API nvmlDeviceGetSupportedGraphicsClocks(
    nvmlDevice_t device, unsigned int memoryClockMHz, unsigned int *count,
    unsigned int *clocksMHz);

nvmlReturn_t DLML_API nvmlDeviceGetAutoBoostedClocksEnabled(
    nvmlDevice_t device, nvmlEnableState_t *isEnabled,
    nvmlEnableState_t *defaultIsEnabled);

nvmlReturn_t DLML_API nvmlDeviceSetAutoBoostedClocksEnabled(
    nvmlDevice_t device, nvmlEnableState_t enabled);

nvmlReturn_t DLML_API nvmlDeviceSetDefaultAutoBoostedClocksEnabled(
    nvmlDevice_t device, nvmlEnableState_t enabled, unsigned int flags);

nvmlReturn_t DLML_API nvmlDeviceGetFanSpeed(nvmlDevice_t device,
                                            unsigned int *speed);

nvmlReturn_t DLML_API nvmlDeviceGetFanSpeed_v2(nvmlDevice_t device,
                                               unsigned int fan,
                                               unsigned int *speed);

nvmlReturn_t DLML_API nvmlDeviceGetTemperature(
    nvmlDevice_t device, nvmlTemperatureSensors_t sensorType,
    unsigned int *temp);

nvmlReturn_t DLML_API nvmlDeviceGetTemperatureThreshold(
    nvmlDevice_t device, nvmlTemperatureThresholds_t thresholdType,
    unsigned int *temp);

nvmlReturn_t DLML_API nvmlDeviceGetPerformanceState(nvmlDevice_t device,
                                                    nvmlPstates_t *pState);

nvmlReturn_t DLML_API nvmlDeviceGetCurrentClocksThrottleReasons(
    nvmlDevice_t device, unsigned long long *clocksThrottleReasons);

nvmlReturn_t DLML_API nvmlDeviceGetSupportedClocksThrottleReasons(
    nvmlDevice_t device, unsigned long long *supportedClocksThrottleReasons);

nvmlReturn_t DLML_API nvmlDeviceGetPowerState(nvmlDevice_t device,
                                              nvmlPstates_t *pState);

nvmlReturn_t DLML_API nvmlDeviceGetPowerManagementMode(nvmlDevice_t device,
                                                       nvmlEnableState_t *mode);

nvmlReturn_t DLML_API nvmlDeviceGetPowerManagementLimit(nvmlDevice_t device,
                                                        unsigned int *limit);

nvmlReturn_t DLML_API nvmlDeviceGetPowerManagementLimitConstraints(
    nvmlDevice_t device, unsigned int *minLimit, unsigned int *maxLimit);

nvmlReturn_t DLML_API nvmlDeviceGetPowerManagementDefaultLimit(
    nvmlDevice_t device, unsigned int *defaultLimit);

nvmlReturn_t DLML_API nvmlDeviceGetPowerUsage(nvmlDevice_t device,
                                              unsigned int *power);

nvmlReturn_t DLML_API nvmlDeviceGetTotalEnergyConsumption(
    nvmlDevice_t device, unsigned long long *energy);

nvmlReturn_t DLML_API nvmlDeviceGetEnforcedPowerLimit(nvmlDevice_t device,
                                                      unsigned int *limit);

nvmlReturn_t DLML_API nvmlDeviceGetGpuOperationMode(
    nvmlDevice_t device, nvmlGpuOperationMode_t *current,
    nvmlGpuOperationMode_t *pending);

nvmlReturn_t DLML_API nvmlDeviceGetMemoryInfo(nvmlDevice_t device,
                                              nvmlMemory_t *memory);

nvmlReturn_t DLML_API nvmlDeviceGetComputeMode(nvmlDevice_t device,
                                               nvmlComputeMode_t *mode);

nvmlReturn_t DLML_API nvmlDeviceGetCudaComputeCapability(nvmlDevice_t device,
                                                         int *major,
                                                         int *minor);

nvmlReturn_t DLML_API nvmlDeviceGetEccMode(nvmlDevice_t device,
                                           nvmlEnableState_t *current,
                                           nvmlEnableState_t *pending);

nvmlReturn_t DLML_API nvmlDeviceGetBoardId(nvmlDevice_t device,
                                           unsigned int *boardId);

nvmlReturn_t DLML_API nvmlDeviceGetMultiGpuBoard(nvmlDevice_t device,
                                                 unsigned int *multiGpuBool);

nvmlReturn_t DLML_API nvmlDeviceGetTotalEccErrors(
    nvmlDevice_t device, nvmlMemoryErrorType_t errorType,
    nvmlEccCounterType_t counterType, unsigned long long *eccCounts);

nvmlReturn_t DLML_API nvmlDeviceGetDetailedEccErrors(
    nvmlDevice_t device, nvmlMemoryErrorType_t errorType,
    nvmlEccCounterType_t counterType, nvmlEccErrorCounts_t *eccCounts);

nvmlReturn_t DLML_API nvmlDeviceGetMemoryErrorCounter(
    nvmlDevice_t device, nvmlMemoryErrorType_t errorType,
    nvmlEccCounterType_t counterType, nvmlMemoryLocation_t locationType,
    unsigned long long *count);

nvmlReturn_t DLML_API nvmlDeviceGetUtilizationRates(
    nvmlDevice_t device, nvmlUtilization_t *utilization);

nvmlReturn_t DLML_API
nvmlDeviceGetEncoderUtilization(nvmlDevice_t device, unsigned int *utilization,
                                unsigned int *samplingPeriodUs);

nvmlReturn_t DLML_API nvmlDeviceGetEncoderCapacity(
    nvmlDevice_t device, nvmlEncoderType_t encoderQueryType,
    unsigned int *encoderCapacity);

nvmlReturn_t DLML_API nvmlDeviceGetEncoderStats(nvmlDevice_t device,
                                                unsigned int *sessionCount,
                                                unsigned int *averageFps,
                                                unsigned int *averageLatency);

nvmlReturn_t DLML_API
nvmlDeviceGetEncoderSessions(nvmlDevice_t device, unsigned int *sessionCount,
                             nvmlEncoderSessionInfo_t *sessionInfos);

nvmlReturn_t DLML_API
nvmlDeviceGetDecoderUtilization(nvmlDevice_t device, unsigned int *utilization,
                                unsigned int *samplingPeriodUs);

nvmlReturn_t DLML_API nvmlDeviceGetFBCStats(nvmlDevice_t device,
                                            nvmlFBCStats_t *fbcStats);

nvmlReturn_t DLML_API
nvmlDeviceGetFBCSessions(nvmlDevice_t device, unsigned int *sessionCount,
                         nvmlFBCSessionInfo_t *sessionInfo);

nvmlReturn_t DLML_API nvmlDeviceGetVbiosVersion(nvmlDevice_t device,
                                                char *version,
                                                unsigned int length);

nvmlReturn_t DLML_API nvmlDeviceGetBridgeChipInfo(
    nvmlDevice_t device, nvmlBridgeChipHierarchy_t *bridgeHierarchy);

nvmlReturn_t DLML_API nvmlDeviceGetComputeRunningProcesses(
    nvmlDevice_t device, unsigned int *infoCount, nvmlProcessInfo_t *infos);

nvmlReturn_t DLML_API nvmlDeviceGetGraphicsRunningProcesses(
    nvmlDevice_t device, unsigned int *infoCount, nvmlProcessInfo_t *infos);

nvmlReturn_t DLML_API nvmlDeviceOnSameBoard(nvmlDevice_t device1,
                                            nvmlDevice_t device2,
                                            int *onSameBoard);

nvmlReturn_t DLML_API
nvmlDeviceGetAPIRestriction(nvmlDevice_t device, nvmlRestrictedAPI_t apiType,
                            nvmlEnableState_t *isRestricted);

nvmlReturn_t DLML_API nvmlDeviceGetSamples(nvmlDevice_t device,
                                           nvmlSamplingType_t type,
                                           unsigned long long lastSeenTimeStamp,
                                           nvmlValueType_t *sampleValType,
                                           unsigned int *sampleCount,
                                           nvmlSample_t *samples);

nvmlReturn_t DLML_API nvmlDeviceGetProcessUtilization(
    nvmlDevice_t device, nvmlProcessUtilizationSample_t *utilization,
    unsigned int *processSamplesCount, unsigned long long lastSeenTimeStamp);

nvmlReturn_t DLML_API nvmlDeviceGetBAR1MemoryInfo(nvmlDevice_t device,
                                                  nvmlBAR1Memory_t *bar1Memory);

nvmlReturn_t DLML_API nvmlDeviceGetViolationStatus(
    nvmlDevice_t device, nvmlPerfPolicyType_t perfPolicyType,
    nvmlViolationTime_t *violTime);

nvmlReturn_t DLML_API nvmlDeviceGetAccountingMode(nvmlDevice_t device,
                                                  nvmlEnableState_t *mode);

nvmlReturn_t DLML_API nvmlDeviceGetAccountingStats(
    nvmlDevice_t device, unsigned int pid, nvmlAccountingStats_t *stats);

nvmlReturn_t DLML_API nvmlDeviceGetAccountingPids(nvmlDevice_t device,
                                                  unsigned int *count,
                                                  unsigned int *pids);

nvmlReturn_t DLML_API nvmlDeviceGetAccountingBufferSize(
    nvmlDevice_t device, unsigned int *bufferSize);

nvmlReturn_t DLML_API nvmlDeviceGetRetiredPages(nvmlDevice_t device,
                                                nvmlPageRetirementCause_t cause,
                                                unsigned int *pageCount,
                                                unsigned long long *addresses);

nvmlReturn_t DLML_API nvmlDeviceGetRetiredPages_v2(
    nvmlDevice_t device, nvmlPageRetirementCause_t cause,
    unsigned int *pageCount, unsigned long long *addresses,
    unsigned long long *timestamps);

nvmlReturn_t DLML_API nvmlDeviceGetRetiredPagesPendingStatus(
    nvmlDevice_t device, nvmlEnableState_t *isPending);

nvmlReturn_t DLML_API nvmlDeviceGetRemappedRows(nvmlDevice_t device,
                                                unsigned int *corrRows,
                                                unsigned int *uncRows,
                                                unsigned int *isPending,
                                                unsigned int *failureOccurred);

nvmlReturn_t DLML_API nvmlDeviceGetRowRemapperHistogram(
    nvmlDevice_t device, nvmlRowRemapperHistogramValues_t *values);

nvmlReturn_t DLML_API nvmlDeviceGetArchitecture(nvmlDevice_t device,
                                                nvmlDeviceArchitecture_t *arch);

nvmlReturn_t DLML_API nvmlDeviceSetPersistenceMode(nvmlDevice_t device,
                                                   nvmlEnableState_t mode);

nvmlReturn_t DLML_API nvmlDeviceSetComputeMode(nvmlDevice_t device,
                                               nvmlComputeMode_t mode);

nvmlReturn_t DLML_API nvmlDeviceSetEccMode(nvmlDevice_t device,
                                           nvmlEnableState_t ecc);

nvmlReturn_t DLML_API nvmlDeviceClearEccErrorCounts(
    nvmlDevice_t device, nvmlEccCounterType_t counterType);

typedef enum nvmlClockLimitId_enum {
  NVML_CLOCK_LIMIT_ID_RANGE_START = 0xffffff00,
  NVML_CLOCK_LIMIT_ID_TDP,
  NVML_CLOCK_LIMIT_ID_UNLIMITED
} nvmlClockLimitId_t;

nvmlReturn_t DLML_API nvmlDeviceSetGpuLockedClocks(nvmlDevice_t device,
                                                   unsigned int minGpuClockMHz,
                                                   unsigned int maxGpuClockMHz);

nvmlReturn_t DLML_API nvmlDeviceResetGpuLockedClocks(nvmlDevice_t device);

nvmlReturn_t DLML_API
nvmlDeviceSetApplicationsClocks(nvmlDevice_t device, unsigned int memClockMHz,
                                unsigned int graphicsClockMHz);

nvmlReturn_t DLML_API nvmlDeviceSetPowerManagementLimit(nvmlDevice_t device,
                                                        unsigned int limit);

nvmlReturn_t DLML_API
nvmlDeviceSetGpuOperationMode(nvmlDevice_t device, nvmlGpuOperationMode_t mode);

nvmlReturn_t DLML_API
nvmlDeviceSetAPIRestriction(nvmlDevice_t device, nvmlRestrictedAPI_t apiType,
                            nvmlEnableState_t isRestricted);

/* Deprecated use MIG functions instead */
nvmlReturn_t DLML_API nvmlDeviceGetClusterRemap(
    nvmlDevice_t device, nvmlClusterRemap_t *clusterRemap);

/* Deprecated use MIG functions instead */
nvmlReturn_t DLML_API nvmlDeviceSetClusterRemap(
    nvmlDevice_t device, nvmlClusterRemap_t *clusterRemap);

nvmlReturn_t DLML_API nvmlDeviceSetAccountingMode(nvmlDevice_t device,
                                                  nvmlEnableState_t mode);

nvmlReturn_t DLML_API nvmlDeviceClearAccountingPids(nvmlDevice_t device);

nvmlReturn_t DLML_API nvmlEventSetCreate(nvmlEventSet_t *set);

nvmlReturn_t DLML_API nvmlDeviceRegisterEvents(nvmlDevice_t device,
                                               unsigned long long eventTypes,
                                               nvmlEventSet_t set);

nvmlReturn_t DLML_API nvmlDeviceGetSupportedEventTypes(
    nvmlDevice_t device, unsigned long long *eventTypes);

nvmlReturn_t DLML_API nvmlEventSetWait(nvmlEventSet_t set,
                                       nvmlEventData_t *data,
                                       unsigned int timeoutms);

nvmlReturn_t DLML_API nvmlEventSetFree(nvmlEventSet_t set);

nvmlReturn_t DLML_API nvmlDeviceModifyDrainState(nvmlPciInfo_t *pciInfo,
                                                 nvmlEnableState_t newState);

nvmlReturn_t DLML_API nvmlDeviceQueryDrainState(
    nvmlPciInfo_t *pciInfo, nvmlEnableState_t *currentState);

nvmlReturn_t DLML_API nvmlDeviceRemoveGpu(nvmlPciInfo_t *pciInfo,
                                          nvmlDetachGpuState_t gpuState,
                                          nvmlPcieLinkState_t linkState);

nvmlReturn_t DLML_API nvmlDeviceDiscoverGpus(nvmlPciInfo_t *pciInfo);

nvmlReturn_t DLML_API nvmlDeviceGetFieldValues(nvmlDevice_t device,
                                               int valuesCount,
                                               nvmlFieldValue_t *values);

typedef struct nvmlBlacklistDeviceInfo_st {
  nvmlPciInfo_t pciInfo;
  char uuid[NVML_DEVICE_UUID_BUFFER_SIZE];
} nvmlBlacklistDeviceInfo_t;

nvmlReturn_t DLML_API nvmlGetBlacklistDeviceCount(unsigned int *deviceCount);

nvmlReturn_t DLML_API nvmlGetBlacklistDeviceInfoByIndex(
    unsigned int index, nvmlBlacklistDeviceInfo_t *info);

#define NVML_DEVICE_MIG_DISABLE 0x0

#define NVML_DEVICE_MIG_ENABLE 0x1

#define NVML_GPU_INSTANCE_PROFILE_1_SLICE 0x0
#define NVML_GPU_INSTANCE_PROFILE_2_SLICE 0x1
#define NVML_GPU_INSTANCE_PROFILE_3_SLICE 0x2
#define NVML_GPU_INSTANCE_PROFILE_4_SLICE 0x3
#define NVML_GPU_INSTANCE_PROFILE_7_SLICE 0x4
#define NVML_GPU_INSTANCE_PROFILE_8_SLICE 0x5
#define NVML_GPU_INSTANCE_PROFILE_COUNT 0x6

typedef struct nvmlGpuInstancePlacement_st {
  unsigned int start;
  unsigned int size;
} nvmlGpuInstancePlacement_t;

typedef struct nvmlGpuInstanceProfileInfo_st {
  unsigned int id;
  unsigned int isP2pSupported;
  unsigned int sliceCount;
  unsigned int instanceCount;
  unsigned int multiprocessorCount;
  unsigned int copyEngineCount;
  unsigned int decoderCount;
  unsigned int encoderCount;
  unsigned int jpegCount;
  unsigned int ofaCount;
  unsigned long long memorySizeMB;
} nvmlGpuInstanceProfileInfo_t;

typedef struct nvmlGpuInstanceInfo_st {
  nvmlDevice_t device;
  unsigned int id;
  unsigned int profileId;
  nvmlGpuInstancePlacement_t placement;
} nvmlGpuInstanceInfo_t;

typedef struct nvmlGpuInstance_st *nvmlGpuInstance_t;

#define NVML_COMPUTE_INSTANCE_PROFILE_1_SLICE 0x0
#define NVML_COMPUTE_INSTANCE_PROFILE_2_SLICE 0x1
#define NVML_COMPUTE_INSTANCE_PROFILE_3_SLICE 0x2
#define NVML_COMPUTE_INSTANCE_PROFILE_4_SLICE 0x3
#define NVML_COMPUTE_INSTANCE_PROFILE_7_SLICE 0x4
#define NVML_COMPUTE_INSTANCE_PROFILE_8_SLICE 0x5
#define NVML_COMPUTE_INSTANCE_PROFILE_COUNT 0x6

#define NVML_COMPUTE_INSTANCE_ENGINE_PROFILE_SHARED 0x0
#define NVML_COMPUTE_INSTANCE_ENGINE_PROFILE_COUNT 0x1

typedef struct nvmlComputeInstanceProfileInfo_st {
  unsigned int id;
  unsigned int sliceCount;
  unsigned int instanceCount;
  unsigned int multiprocessorCount;
  unsigned int sharedCopyEngineCount;
  unsigned int sharedDecoderCount;
  unsigned int sharedEncoderCount;
  unsigned int sharedJpegCount;
  unsigned int sharedOfaCount;
} nvmlComputeInstanceProfileInfo_t;

typedef struct nvmlComputeInstanceInfo_st {
  nvmlDevice_t device;
  nvmlGpuInstance_t gpuInstance;
  unsigned int id;
  unsigned int profileId;
} nvmlComputeInstanceInfo_t;

typedef struct nvmlComputeInstance_st *nvmlComputeInstance_t;

nvmlReturn_t DLML_API nvmlDeviceSetMigMode(nvmlDevice_t device,
                                           unsigned int mode,
                                           nvmlReturn_t *activationStatus);

nvmlReturn_t DLML_API nvmlDeviceGetMigMode(nvmlDevice_t device,
                                           unsigned int *currentMode,
                                           unsigned int *pendingMode);

nvmlReturn_t DLML_API
nvmlDeviceGetGpuInstanceProfileInfo(nvmlDevice_t device, unsigned int profile,
                                    nvmlGpuInstanceProfileInfo_t *info);

nvmlReturn_t DLML_API nvmlDeviceGetGpuInstancePossiblePlacements(
    nvmlDevice_t device, unsigned int profileId,
    nvmlGpuInstancePlacement_t *placements, unsigned int *count);

nvmlReturn_t DLML_API nvmlDeviceGetGpuInstanceRemainingCapacity(
    nvmlDevice_t device, unsigned int profileId, unsigned int *count);

nvmlReturn_t DLML_API
nvmlDeviceCreateGpuInstance(nvmlDevice_t device, unsigned int profileId,
                            nvmlGpuInstance_t *gpuInstance);

nvmlReturn_t DLML_API nvmlGpuInstanceDestroy(nvmlGpuInstance_t gpuInstance);

nvmlReturn_t DLML_API nvmlDeviceGetGpuInstances(nvmlDevice_t device,
                                                unsigned int profileId,
                                                nvmlGpuInstance_t *gpuInstances,
                                                unsigned int *count);

nvmlReturn_t DLML_API nvmlDeviceGetGpuInstanceById(
    nvmlDevice_t device, unsigned int id, nvmlGpuInstance_t *gpuInstance);

nvmlReturn_t DLML_API nvmlGpuInstanceGetInfo(nvmlGpuInstance_t gpuInstance,
                                             nvmlGpuInstanceInfo_t *info);

nvmlReturn_t DLML_API nvmlGpuInstanceGetComputeInstanceProfileInfo(
    nvmlGpuInstance_t gpuInstance, unsigned int profile,
    unsigned int engProfile, nvmlComputeInstanceProfileInfo_t *info);

nvmlReturn_t DLML_API nvmlGpuInstanceGetComputeInstanceRemainingCapacity(
    nvmlGpuInstance_t gpuInstance, unsigned int profileId, unsigned int *count);

nvmlReturn_t DLML_API nvmlGpuInstanceCreateComputeInstance(
    nvmlGpuInstance_t gpuInstance, unsigned int profileId,
    nvmlComputeInstance_t *computeInstance);

nvmlReturn_t DLML_API
nvmlComputeInstanceDestroy(nvmlComputeInstance_t computeInstance);

nvmlReturn_t DLML_API nvmlGpuInstanceGetComputeInstances(
    nvmlGpuInstance_t gpuInstance, unsigned int profileId,
    nvmlComputeInstance_t *computeInstances, unsigned int *count);

nvmlReturn_t DLML_API nvmlGpuInstanceGetComputeInstanceById(
    nvmlGpuInstance_t gpuInstance, unsigned int id,
    nvmlComputeInstance_t *computeInstance);

nvmlReturn_t DLML_API nvmlComputeInstanceGetInfo(
    nvmlComputeInstance_t computeInstance, nvmlComputeInstanceInfo_t *info);

nvmlReturn_t DLML_API nvmlDeviceIsMigDeviceHandle(nvmlDevice_t device,
                                                  unsigned int *isMigDevice);

nvmlReturn_t DLML_API nvmlDeviceGetGpuInstanceId(nvmlDevice_t device,
                                                 unsigned int *id);

nvmlReturn_t DLML_API nvmlDeviceGetComputeInstanceId(nvmlDevice_t device,
                                                     unsigned int *id);

nvmlReturn_t DLML_API nvmlDeviceGetMaxMigDeviceCount(nvmlDevice_t device,
                                                     unsigned int *count);

nvmlReturn_t DLML_API nvmlDeviceGetMigDeviceHandleByIndex(
    nvmlDevice_t device, unsigned int index, nvmlDevice_t *migDevice);

nvmlReturn_t DLML_API nvmlDeviceGetDeviceHandleFromMigDeviceHandle(
    nvmlDevice_t migDevice, nvmlDevice_t *device);

//! Reset GPU device. Applies to only physical device, but not MIG device
nvmlReturn_t DLML_API nvmlDeviceResetGpu(nvmlDevice_t device);

typedef struct nvmlDDRUtilization_st {
  unsigned int readUtil[NVML_MAX_CLUSTER_NUMBER][4];
  unsigned int writeUtil[NVML_MAX_CLUSTER_NUMBER][4];
} nvmlDDRUtilization_t;

//! Set ddr utilization sample enable state
nvmlReturn_t DLML_API
nvmlDeviceSetDDRUtilizationEnabled(nvmlDevice_t device, nvmlEnableState_t mode);

//! Get ddr utilization for each channel
//!
//! \param[in] device can be nvml device or MIG device
//! \param[out] ddrUtilization ddr utilization info, must NOT be NULL
//! \param[out] samplingPeriodUs sampling period in micro-seconds
//!
nvmlReturn_t DLML_API nvmlDeviceGetDDRUtilization(
    nvmlDevice_t device, nvmlDDRUtilization_t *ddrUtilization,
    unsigned int *samplingPeriodUs);

//! Get device profile name
//!
//! \param[in] device can be nvml device or MIG device
//! \param[in] profile fill with device profile on success
//! \param[in] length max length of \a profile string
nvmlReturn_t DLML_API nvmlDeviceGetProfile(nvmlDevice_t device, char *profile,
                                           unsigned int length);

#ifdef __cplusplus
}
#endif

#endif
