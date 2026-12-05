package mock

const (
	Dolce = `"0":{"DeviceName":"Lovense Dolce","DeviceIndex":0,"DeviceMessageTimingGap":100,"DeviceFeatures":{
		"0":{"FeatureIndex":0,"FeatureDescription":"","Output":{"Vibrate":{"Value":[0,20]}}},
		"1":{"FeatureIndex":1,"FeatureDescription":"","Output":{"Vibrate":{"Value":[0,20]}}},
		"2":{"FeatureIndex":2,"FeatureDescription":"battery Level","Input":{"Battery":{"Value":[[0,100]],"Command":["Read"]}}}}}`

	Stroker = `"1":{"DeviceName":"Test Stroker","DeviceIndex":1,"DeviceMessageTimingGap":0,"DeviceFeatures":{
		"0":{"FeatureIndex":0,"FeatureDescription":"Stroke","Output":{"Position":{"Value":[0,100]},"HwPositionWithDuration":{"Value":[0,100],"Duration":[0,100000]}}},
		"1":{"FeatureIndex":1,"FeatureDescription":"Squeeze","Input":{"Pressure":{"Value":[[0,65535]],"Command":["Subscribe"]}}}}}`
)
