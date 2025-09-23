package v1beta1

type HPUDeviceInfos []*HPUDeviceInfo
type RingName string

const (
	HPURingA RingName = "HPURingA"
	HPURingB RingName = "HPURingB"
)

type HPUDeviceInfo struct {
	ID    string   `json:"id,omitempty"`   // e.g., "hpu910-0,hpu910-1"
	Minor int32    `json:"minor"`          // e.g., 0
	Ring  RingName `json:"ring,omitempty"` //e.g., "HPURingA,HPURingB"
}
