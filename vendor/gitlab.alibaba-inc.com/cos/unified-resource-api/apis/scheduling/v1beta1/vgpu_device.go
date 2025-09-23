package v1beta1

// vgpu-device demo:
/*
kind: Device
spec:
	nodeName: "i-xxfdasfdsa"
	devices:
	- deviceType: "gpu-device"
	  extendInfos:
	    vgpu-device: true
*/
const (
	// for vgpu device: need insert key/value in Device.spec.devices.extendInfos
	VGPUExtendInfoKey   = "vgpu-device"
	VGPUExtendInfoValue = "true"
)

func (d *DeviceInfo) GetDeviceType() DeviceType {
	if d.IsVGPUDevice() {
		return VGPU
	}
	return d.DeviceType
}

func (d *DeviceInfo) IsVGPUDevice() bool {
	if v, ok := d.ExtendInfos[VGPUExtendInfoKey]; ok && v == VGPUExtendInfoValue {
		return true
	}
	return false
}

func (d *DeviceInfo) SetDeviceToVGPUDevice() {
	d.ExtendInfos[VGPUExtendInfoKey] = VGPUExtendInfoValue
}
