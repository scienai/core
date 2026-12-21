//go:build android
package hardware

import (
	"github.com/pkg/errors"
)

var (
	player  *Player
	context *Context
)

func defaultPlayerOpen() error {
	var sampleRate int=44100
	var numBytes int=44100
	var err error
	context, err = NewContext(int(sampleRate), 1, 2, numBytes)
	if err != nil {
		return errors.Wrap(err, "failed to initialize speaker")
	}
	player = context.NewPlayer()
	return nil
}

// Close closes the playback and the driver. In most cases, there is certainly no need to call Close
// even when the program doesn't play anymore, because in properly set systems, the default mixer
// handles multiple concurrent processes. It's only when the default device is not a virtual but hardware
// device, that you'll probably want to manually manage the device from your application.
func defaultPlayerClose() {
	if player != nil {
		player.Close()
		context.Close()
		player = nil
	}
}

func speakerInitOSOverride() {
	defaultPlayerOpen()
}

func speakerNamesOSOverride() (ids []string) {
	ids=append(ids, "default")
	return ids
}

func speakerPlayOSOverride(id string, pcm []int16) bool {
	pcmz:=make([]byte,len(pcm)*2)
	pcmz=pcmz[:0]
	for _, va:=range pcm {
		pcmz=append(pcmz, byte(va))
		pcmz=append(pcmz, byte(va>>8))
	}
	player.Write(pcmz)
	return true
}
