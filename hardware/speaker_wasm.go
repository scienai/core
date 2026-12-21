package hardware

import (
	"github.com/pkg/errors"
)

func speakerInitOSOverride() {
	
}

func speakerNamesOSOverride() (ids []string) {
	return ids
}

func speakerPlayOSOverride(id string, pcm []byte) bool {
	return false
}
