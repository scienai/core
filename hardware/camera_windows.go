package hardware

import (
	"fmt"
	"runtime"
	"gocv.io/x/gocv"
)

var (
	webcam *gocv.VideoCapture
	deviceID int =0
)

func cameraOpenOSOverride() error {
	var err error
	webcam, err = gocv.OpenVideoCapture(deviceID)
	if err != nil {
		fmt.Printf("Error opening video capture device: %v\n", deviceID)
		return err
	}
	runtime.SetFinalizer(webcam, (*gocv.VideoCapture).Close)
	return nil
}

func cameraCloseOSOverride() error {
	return nil
}

func cameraNamesOSOverride() (ids []string) {
	ids=append(ids, "default")
	return ids
}

func cameraGetPictureOSOverride(id string, pic *[]byte) bool {
	img := gocv.NewMat()
	//defer img.Close()
	if ok := webcam.Read(&img); !ok {
		fmt.Printf("cannot read device %v\n", deviceID)
		return false
	}
	if img.Empty() {
		fmt.Printf("no image on device %v\n", deviceID)
		return false
	}
	*pic=img.ToBytes()
	return true
}
