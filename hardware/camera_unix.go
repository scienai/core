//go:build !windows && !android && !ios && !wasm && !js
package hardware


func micOpenOSOverride() error {
	return nil
}

func micCloseOSOverride() error {
	return nil
}

func micNamesOSOverride() (ids []string) {
	ids=append(ids, "default")
	return ids
}

func micRecordPCMOSOverride(id string, pcm *[]int16) bool {
	return false
}
