package mock

import (
	"fmt"
	"strings"
)

func Devices(toys ...string) string {
	return deviceList(0, toys)
}

func accepted(request Request) string {
	return fmt.Sprintf(`[{"Ok":{"Id":%v}}]`, request.ID)
}

func refused(request Request) string {
	return fmt.Sprintf(`[{"Error":{"Id":%v,"ErrorMessage":"not today","ErrorCode":4}}]`, request.ID)
}

func greeting(request Request, version, pingTime int) string {
	return fmt.Sprintf(`[{"ServerInfo":{"Id":%v,"ServerName":"Mock Intiface","MaxPingTime":%d,"ProtocolVersionMajor":%d,"ProtocolVersionMinor":0}}]`, request.ID, pingTime, version)
}

func deviceList(id any, toys []string) string {
	return fmt.Sprintf(`[{"DeviceList":{"Id":%v,"Devices":{%s}}}]`, id, strings.Join(toys, ","))
}

func reading(id any, request Request, value int) string {
	return fmt.Sprintf(`[{"InputReading":{"Id":%v,"DeviceIndex":%v,"FeatureIndex":%v,"Reading":{"%v":{"Value":%d}}}}]`, id, request.Fields["DeviceIndex"], request.Fields["FeatureIndex"], request.Fields["Type"], value)
}
