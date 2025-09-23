package v1beta1

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"

	"k8s.io/apimachinery/pkg/api/resource"
)

type GPUModel string

const (
	A100_SXM4_80GB GPUModel = "A100-SXM4-80GB"
	A100_PCIE_80GB GPUModel = "A100-PCIE-80GB"
	A100_SXM4_40GB GPUModel = "A100-SXM4-40GB"
	A100_PCIE_40GB GPUModel = "A100-PCIE-40GB"
	A30            GPUModel = "A30"
	H100           GPUModel = "H100"
)

type MIGMode string

const (
	NodeMIGModeLabel                 = "alibabacloud.com/mig-mode"          // 由单机Node profile组件更新，表示当前实际状态
	NodeMIGModeExpectedLabel         = "alibabacloud.com/mig-mode-expected" // 由集群admin下发，单机Node profile组件识别并进行reconcile
	MIGModeOff               MIGMode = "off"
	MIGModeStatic            MIGMode = "static"
	MIGModeDynamic           MIGMode = "dynamic"
)

type MIGName string

const (
	// A100-80G
	MIG_1G_10GB MIGName = "nvidia.com/mig-1g.10gb"
	MIG_2G_20GB MIGName = "nvidia.com/mig-2g.20gb"
	MIG_3G_40GB MIGName = "nvidia.com/mig-3g.40gb"
	MIG_4G_40GB MIGName = "nvidia.com/mig-4g.40gb"
	MIG_7G_80GB MIGName = "nvidia.com/mig-7g.80gb"

	// A100-40G
	MIG_1G_5GB  MIGName = "nvidia.com/mig-1g.5gb"
	MIG_2G_10GB MIGName = "nvidia.com/mig-2g.10gb"
	MIG_3G_20GB MIGName = "nvidia.com/mig-3g.20gb"
	MIG_4G_20GB MIGName = "nvidia.com/mig-4g.20gb"
	MIG_7G_40GB MIGName = "nvidia.com/mig-7g.40gb"

	// A30-24G
	MIG_1G_6GB  MIGName = "nvidia.com/mig-1g.6gb"
	MIG_2G_12GB MIGName = "nvidia.com/mig-2g.12gb"
	MIG_4G_24GB MIGName = "nvidia.com/mig-4g.24gb"
)

// MIG规格对应的卡型号
var validGPUModelsForMIG = map[MIGName][]GPUModel{
	MIG_1G_10GB: {A100_SXM4_80GB, A100_PCIE_80GB},
	MIG_2G_20GB: {A100_SXM4_80GB, A100_PCIE_80GB},
	MIG_3G_40GB: {A100_SXM4_80GB, A100_PCIE_80GB},
	MIG_4G_40GB: {A100_SXM4_80GB, A100_PCIE_80GB},
	MIG_7G_80GB: {A100_SXM4_80GB, A100_PCIE_80GB},
	MIG_1G_5GB:  {A100_SXM4_40GB, A100_PCIE_40GB},
	MIG_2G_10GB: {A100_SXM4_40GB, A100_PCIE_40GB},
	MIG_3G_20GB: {A100_SXM4_40GB, A100_PCIE_40GB},
	MIG_4G_20GB: {A100_SXM4_40GB, A100_PCIE_40GB},
	MIG_7G_40GB: {A100_SXM4_40GB, A100_PCIE_40GB},
	MIG_1G_6GB:  {A30},
	MIG_2G_12GB: {A30},
	MIG_4G_24GB: {A30},
}

const Gi = 1024 * 1024 * 1024

// MIG规格对应的精确显存字节数
var MIGExactMemMap = map[MIGName]int64{
	MIG_1G_10GB: 9.5 * Gi,
	MIG_2G_20GB: 19.5 * Gi,
	MIG_3G_40GB: 39.5 * Gi,
	MIG_4G_40GB: 39.5 * Gi,
	MIG_7G_80GB: 79.25 * Gi,
	MIG_1G_5GB:  4.75 * Gi,
	MIG_2G_10GB: 9.75 * Gi,
	MIG_3G_20GB: 19.625 * Gi,
	MIG_4G_20GB: 19.625 * Gi,
	MIG_7G_40GB: 39.5 * Gi,
	MIG_1G_6GB:  6 * Gi, // todo: A30数据待校正
	MIG_2G_12GB: 12 * Gi,
	MIG_4G_24GB: 24 * Gi,
}

var MIGSliceCountMap = map[MIGName]int64{
	MIG_1G_10GB: 1,
	MIG_2G_20GB: 2,
	MIG_3G_40GB: 3,
	MIG_4G_40GB: 4,
	MIG_7G_80GB: 7,
	MIG_1G_5GB:  1,
	MIG_2G_10GB: 2,
	MIG_3G_20GB: 3,
	MIG_4G_20GB: 4,
	MIG_7G_40GB: 7,
	MIG_1G_6GB:  1,
	MIG_2G_12GB: 2,
	MIG_4G_24GB: 4,
}

var GPUSliceCountMap = map[GPUModel]int64{
	A100_SXM4_80GB: 7,
	A100_PCIE_80GB: 7,
	A100_SXM4_40GB: 7,
	A100_PCIE_40GB: 7,
	A30:            4,
}

// 卡型号对应的精确显存总量
var GPUExactMemMap = map[GPUModel]int64{
	A100_SXM4_80GB: 85198045184,
	A100_PCIE_80GB: 85198045184,
	A100_SXM4_40GB: 42505076736, // todo: 40GB A100数据待校正
	A100_PCIE_40GB: 42505076736,
	A30:            25436553216,
}

type GPUDeviceSource struct {
	List     []CommonDeviceSpec `json:"list,omitempty"`
	Topology *GpuTopology       `json:"topology,omitempty"`
}

type GpuTopology struct {
	// 2D array of p2p linkMeta, indexed by device minor
	Links [][]GpuLink `json:"links,omitempty"`
}
type GpuLink struct {
	Type      GpuLinkType `json:"gpuLinkType,omitempty"`
	Bandwidth int64       `json:"bandwidth,omitempty"` // benchmarked with real tests
}

type GpuLinkType string

// Currently supported GPU p2p link types
const (
	FourNVLinks    GpuLinkType = "FourNVLinks"    // Four NVLinks, corresponding to "NV4" in the output of command `nvidia-smi topo -m`.
	ThreeNVLinks   GpuLinkType = "ThreeNVLinks"   // Three NVLinks, corresponding to "NV3"
	TwoNVLinks     GpuLinkType = "TwoNVLinks"     // Two NVLinks, corresponding to "NV2"
	SingleNVLink   GpuLinkType = "SingleNVLink"   // Single NVLink, corresponding to "NV"
	SameBoard      GpuLinkType = "SameBoard"      // On same board, corresponding to "PSB"
	SingleSwitch   GpuLinkType = "SingleSwitch"   // Need to traverse one PCIe switch to talk, corresponding to "PIX"
	MultipleSwitch GpuLinkType = "MultipleSwitch" // Need to traverse multiple PCIe switch to talk, corresponding to "PXB"
	HostBridge     GpuLinkType = "HostBridge"     // Talk over host bridge, corresponding to "PHB"
	SameCPUSocket  GpuLinkType = "SameCPUSocket"  // Connected to same CPU (Same NUMA node), corresponding to "NODE"
	CrossCPUSocket GpuLinkType = "CrossCPUSocket" // Cross CPU through socket-level link (e.g. QPI), corresponding to "SYS"
	UnknownType    GpuLinkType = "Unknown"
)

type GPUInstanceInfo struct {
	GIID             uint32                 `json:"giID"`      // the index of GI instance
	ProfileID        uint32                 `json:"profileID"` // the code of GI type, defined by NVIDIA
	MemorySizeMB     uint64                 `json:"memorySizeMB"`
	Placement        MIGInstancePlacement   `json:"placement,omitempty"`
	ComputeInstances []*ComputeInstanceInfo `json:"computeInstances,omitempty"`
}

// MIG related apis
type MIGInstancePlacement struct {
	Start uint32 `json:"start"` // slice index
	Size  uint32 `json:"size"`  // number of slices
}

type ComputeInstanceInfo struct {
	CIID      uint32               `json:"ciID"`      // the index of CI instance
	UUID      string               `json:"uuid"`      // the UUID of CI instance
	ProfileID uint32               `json:"profileID"` // the code of CI type, defined by NVIDIA
	Placement MIGInstancePlacement `json:"placement,omitempty"`
	Quantity  resource.Quantity    `json:"quantity"`
}

type MIGRequestInfoMap map[MIGRequestInfo]resource.Quantity
type MIGRequestInfo struct {
	MIGName MIGName `json:"migName"`
	GISize  uint32  `json:"giSize"`
	CISize  uint32  `json:"ciSize"`
	Memory  int64   `json:"memory,omitempty"`
}

type MIGRequestInfoForMarshal struct {
	MIGName       string `json:"migName"`
	GISize        uint32 `json:"giSize"`
	CISize        uint32 `json:"ciSize"`
	Memory        int64  `json:"memory,omitempty"`
	QuantityMilli int64  `json:"quantityMilli,omitempty"`
}

func (migMap MIGRequestInfoMap) MarshalJSON() ([]byte, error) {
	result := make([]MIGRequestInfoForMarshal, 0)
	for migReq, quantity := range migMap {
		migReqForMarshal := MIGRequestInfoForMarshal{
			MIGName:       string(migReq.MIGName),
			GISize:        migReq.GISize,
			CISize:        migReq.CISize,
			Memory:        migReq.Memory,
			QuantityMilli: quantity.MilliValue(),
		}
		result = append(result, migReqForMarshal)
	}
	return json.Marshal(result)
}

// MIG实例规格和卡型号有映射关系（一对多），例如7c_7g_80gb只能在A100_SXM4_80GB和A100_PCIE_80GB上创建出来
func GetGPUModelsForMIG(migName MIGName) []GPUModel {
	return validGPUModelsForMIG[migName]
}

// MIG的实际显存大小与标称有出入，此处获取精确的显存大小
func GetExactGPUMemoryForMIG(migName MIGName) int64 {
	return MIGExactMemMap[migName]
}

func IsValidMIGResourceName(resName string) bool {
	_, ok := validGPUModelsForMIG[MIGName(resName)]
	return ok
}

// Qualified mig resource name is of the form nvidia.com/mig-<slice_count>g.<memory_size>gb
func ParseMIGRequestInfo(resName string) (*MIGRequestInfo, error) {
	if !IsValidMIGResourceName(resName) {
		return nil, fmt.Errorf("resource name %s not a valid mig name", resName)
	}
	validPattern := "^nvidia.com/mig-([0-9]+)g.([0-9]+)gb*"
	exp, err := regexp.Compile(validPattern)
	if err != nil {
		return nil, fmt.Errorf("resource name %s not in the form nvidia.com/mig-<slice_count>g.<memory_size>gb", resName)
	}
	matches := exp.FindStringSubmatch(resName)
	if len(matches) != 3 {
		return nil, fmt.Errorf("resource name %s not in the form nvidia.com/mig-<slice_count>g.<memory_size>gb", resName)
	}
	sliceCount, _ := strconv.Atoi(matches[1])
	memory, ok := MIGExactMemMap[MIGName(resName)]
	if !ok {
		return nil, fmt.Errorf("failed to find exact gpu memory for mig %s", resName)
	}

	return &MIGRequestInfo{
		MIGName: MIGName(resName),
		GISize:  uint32(sliceCount),
		CISize:  uint32(sliceCount),
		Memory:  memory,
	}, nil
}

func GetMigName(detailedModel GPUModel, giSize uint32) MIGName {
	if detailedModel == A100_PCIE_80GB || detailedModel == A100_SXM4_80GB {
		switch giSize {
		case 1:
			return MIG_1G_10GB
		case 2:
			return MIG_2G_20GB
		case 3:
			return MIG_3G_40GB
		case 4:
			return MIG_4G_40GB
		case 7:
			return MIG_7G_80GB
		}
	}

	if detailedModel == A100_PCIE_40GB || detailedModel == A100_SXM4_40GB {
		switch giSize {
		case 1:
			return MIG_1G_5GB
		case 2:
			return MIG_2G_10GB
		case 3:
			return MIG_3G_20GB
		case 4:
			return MIG_4G_20GB
		case 7:
			return MIG_7G_40GB
		}
	}

	if detailedModel == A30 {
		switch giSize {
		case 1:
			return MIG_1G_6GB
		case 2:
			return MIG_2G_12GB
		case 4:
			return MIG_4G_24GB
		}
	}
	return ""
}

func IsNodeMIGModeEnabled(labels map[string]string) bool {
	migMode, ok := labels[NodeMIGModeLabel]
	if !ok {
		return false
	}
	if migMode == string(MIGModeStatic) || migMode == string(MIGModeDynamic) {
		return true
	}
	return false
}

// 按照MIG slice占比来计算
func GetMIGRatio(resName string) (int64, error) {
	if !IsValidMIGResourceName(resName) {
		return 0, fmt.Errorf("invalid MIG resource name")
	}
	migSliceCount, ok := MIGSliceCountMap[MIGName(resName)]
	if !ok {
		return 0, fmt.Errorf("MIG slice count not defined")
	}

	gpuModels := GetGPUModelsForMIG(MIGName(resName))
	// 如果一个MIGName可对应多种卡型号，但他们的slice数量一定是相同的，因此只需要取其中一个
	var gpuSliceCount int64
	for _, model := range gpuModels {
		if count, ok := GPUSliceCountMap[model]; ok {
			gpuSliceCount = count
		}
	}
	if gpuSliceCount == 0 {
		return 0, fmt.Errorf("GPU slice count not defined")
	}
	return migSliceCount * 100 / gpuSliceCount, nil
}
