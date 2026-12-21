package hardware

import (
	"fmt"
	"github.com/KarpelesLab/static_portaudio"
)

var (
	rcdpcm []int16
	stream *portaudio.Stream
)

func micOpenOSOverride() error {
	portaudio.Initialize()
	rcdpcm = make([]int16, 44100)
	var err error
	stream, err = portaudio.OpenDefaultStream(1, 0, 44100, len(rcdpcm), rcdpcm)
	if err!=nil {
		fmt.Println("micOpenOSOverride error",err)
		return err
	}
	err=stream.Start()
	if err!=nil {
		fmt.Println("micOpenOSOverride error",err)
		return err
	}
	return nil
}

func micCloseOSOverride() error {
	portaudio.Terminate()
	stream.Close()
	return nil
}

func micNamesOSOverride() (ids []string) {
	ids=append(ids, "default")
	return ids
}

func micRecordPCMOSOverride(id string, pcm *[]int16) bool {
	er:=stream.Read()
	if er==nil {
		*pcm=rcdpcm
		return true
	}
	return false
}

