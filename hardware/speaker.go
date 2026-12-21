package hardware


type Speaker struct {

}

func NewSpeaker() *Speaker {
	s:=&Speaker{}
	speakerInitOSOverride()
	return s
}

func (s *Speaker)Names() []string {
	return speakerNamesOSOverride()
}

func (s *Speaker)Play(id string, pcm []int16) bool {
	return speakerPlayOSOverride(id, pcm)
}
