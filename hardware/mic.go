package hardware


type Mic struct {
	
}

func NewMic() *Mic {
	s:=&Mic{}
	er:=micOpenOSOverride()
	if er==nil {
		return s
	}
	return s
}

func (s *Mic)Close() error {
	return micCloseOSOverride()
}

func (s *Mic)Names() []string {
	return micNamesOSOverride()
}

func (s *Mic)RecordPCM(id string, pcm *[]int16) bool {
	return micRecordPCMOSOverride(id, pcm)
}
