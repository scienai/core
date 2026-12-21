package hardware

type Camera struct {
}

func NewCamera() *Camera {
	s := &Camera{}
	er := cameraOpenOSOverride()
	if er == nil {
		return s
	}
	return nil
}

func (s *Camera) Close() error {
	return cameraCloseOSOverride()
}

func (s *Camera) Names() []string {
	return cameraNamesOSOverride()
}

func (s *Camera) GetPicture(id string, pic *[]byte) bool {
	return cameraGetPictureOSOverride(id, pic)
}
