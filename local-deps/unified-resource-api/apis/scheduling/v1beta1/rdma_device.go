package v1beta1

import (
	"encoding/json"
)

// 以下在 DeviceTopology 中
type RDMADeviceInfos []*RDMADeviceInfo

type RDMADeviceInfo struct {
	Name       string   `json:"name,omitempty"`   // e.g., "mlx5_bond_0"  对应节点拓扑文件中的ibdev
	Minor      int32    `json:"minor,omitempty"`  // e.g., 0
	UVerbs     string   `json:"uVerbs,omitempty"` //e.g., "/dev/infiniband/uverbs1"
	Bond       uint32   `json:"bond,omitempty"`
	BondSlaves []string `json:"bondSlaves,omitempty"` //e.g., ["eth1","eth2"]
}

func NewRDMADeviceInfo(name, uverbs string, bond uint32, bondSlaves []string) *RDMADeviceInfo {
	return &RDMADeviceInfo{
		Name:       name,
		UVerbs:     uverbs,
		Bond:       bond,
		BondSlaves: bondSlaves,
	}
}

// VFType 在 Alloc.VFs 和 CommonDeviceSpec.ExtendInfo 中
type VFType string

const (
	VFTypeGPU     VFType = "vf_gpu"
	VFTypeCPU     VFType = "vf_cpu"
	VFTypeStorage VFType = "vf_storage"
)

// 以下在 Alloc.VFs 和 CommonDeviceSpec.ExtendInfo 中
type VFPriority string

const (
	VFPriorityHigh VFPriority = "VFPriorityHigh"
	VFPriorityLow  VFPriority = "VFPriorityLow"
)

const RDMAExtendInfoVFInfo = "VFInfo"

const RDMAExtendInfoEfaMacAddr = "efaMacAddr"

// 每张网卡的配置
type VFInfo struct {
	VFEnabled bool  `json:"vfEnabled,omitempty"`
	VFs       []*VF `json:"vfs,omitempty"`
}

// VF信息
type VF struct {
	ID         string     `json:"id"`             // BDF	e.g., "0000:b4:01.0", "0000:b4:01.1"
	Minor      int32      `json:"minor"`          // 序号	e.g., 0, 1
	Type       VFType     `json:"type,omitempty"` // 类型	e.g., "vf_gpu", "vf_cpu", "vf_storage"
	Priority   VFPriority `json:"priority"`
	EfaMacAddr string     `json:"efaMacAddr,omitempty"` // efa网卡的mac地址
}

func ParseVFInfo(extendInfo map[string]string) *VFInfo {
	vfInfoStr, ok := extendInfo[RDMAExtendInfoVFInfo]
	if !ok {
		return nil
	}
	vfInfo := &VFInfo{}
	err := json.Unmarshal([]byte(vfInfoStr), vfInfo)
	if err != nil {
		return nil
	}
	return vfInfo
}

func GenVFInfoStr(vfInfo *VFInfo) string {
	if vfInfo == nil {
		return ""
	}
	vfInfoStr, err := json.Marshal(vfInfo)
	if err != nil {
		return ""
	}
	return string(vfInfoStr)
}
