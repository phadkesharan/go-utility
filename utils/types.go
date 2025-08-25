package utils

type StreamControl struct {
	ReadyToReceiveCommandCh chan bool
	StopLiveStreamCh        chan bool
	StopPlaybackCh          chan bool
	IsStreaming             bool
	IsPlayback              bool
}

func NewStreamControl() StreamControl {
	return StreamControl{
		ReadyToReceiveCommandCh: make(chan bool, 1),
		StopLiveStreamCh:        make(chan bool, 1),
		StopPlaybackCh:          make(chan bool, 1),
		IsStreaming:             false,
		IsPlayback:              false,
	}
}
