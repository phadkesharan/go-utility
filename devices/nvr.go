package devices

import (
	"log"
	"net"
	"time"

	"github.com/mx-playground/virtual-ci-device/commands"
	"github.com/mx-playground/virtual-ci-device/streaming"
	"github.com/mx-playground/virtual-ci-device/utils"
)

func RunVirtualNVR(cameraNumber int, serverAddr string, fps int, codec string, loop, verbose bool, model, productName string, framesH264 [][]streaming.NALUnitH264, framesH265 [][]streaming.NALUnitH265, nvrChannels int, baseMACAddress string, channelEvent utils.ChannelEvent) {
	mac := utils.GetSequentialMACforNVR(baseMACAddress, cameraNumber)

	log.Printf("Camera %d: Starting with MAC %s", cameraNumber, mac)

	var loginStatus int
	var did string
	var pollInterval int
	var conn net.Conn

	// Send REQ_LOG until login is successful
	for {
		// Connect to server
		var err error
		conn, err = net.Dial("tcp", serverAddr)
		if err != nil {
			log.Printf("Camera %d: TCP connect error: %v", cameraNumber, err)
			time.Sleep(5 * time.Second)
			continue
		}

		loginReq := commands.BuildLoginRequestNVR(mac, productName, model, nvrChannels)
		conn.Write(loginReq)
		log.Printf("Camera %d: loginReq: %q", cameraNumber, loginReq)
		log.Printf("Camera %d: Sent REQ_LOG", cameraNumber)

		// Wait for login response
		resp := make([]byte, 256)
		n, err := conn.Read(resp)
		if err != nil {
			log.Printf("Camera %d: Error reading login response: %v", cameraNumber, err)
			conn.Close()
			time.Sleep(5 * time.Second)
			continue
		}
		log.Printf("Camera %d: Login response: %q", cameraNumber, resp[:n])
		loginStatus, did, _, pollInterval = commands.ParseLoginResponse(resp[:n])
		if loginStatus == 0 {
			break
		}
		log.Printf("Camera %d: Login failed, status=%d. Retrying...", cameraNumber, loginStatus)
		conn.Close()
		time.Sleep(6 * time.Second)
	}

	log.Printf("Camera %d: Login successful, DID=%s, PollInterval=%d", cameraNumber, did, pollInterval)

	time.Sleep(5 * time.Second) // Wait for server to process login

	streamControl := utils.NewStreamControl()
	go longPoller(conn, did, &pollInterval, streamControl.ReadyToReceiveCommandCh)

	if channelEvent.IsEnabled {
		go eventLoop(conn, did, channelEvent)
	}

	// Wait for signal from longPoller before proceeding
	for range streamControl.ReadyToReceiveCommandCh {
		commandConn := ackDidAndGetStreamConn(serverAddr, did)

		if commandConn == nil {
			log.Printf("Camera %d: Failed to get command connection", cameraNumber)
			continue
		}
		parseCommandAndRespond(commandConn, streamControl, fps, cameraNumber, codec, loop, verbose, framesH264, framesH265)
	}
}

func parseCommandAndRespond(conn net.Conn, streamControl utils.StreamControl, fps, cameraNumber int, codec string, loop, verbose bool, framesH264 [][]streaming.NALUnitH264, framesH265 [][]streaming.NALUnitH265) {
	cmdBuf := make([]byte, 256)
	n, err := conn.Read(cmdBuf)
	if err != nil {
		log.Println("Error reading command:", err)
		return
	}
	cmd := commands.ParseCommandNVR(cmdBuf[:n])

	switch cmd.Name {
	case commands.HEALTH_STS:
		resp := commands.BuildCommandResponseMultiValueNVR("0", commands.OnesString(96), commands.OnesString(96), commands.OnesString(96), commands.OnesString(96), commands.OnesString(96))
		conn.Write(resp)
		log.Println("Responded to Health Status")
	case commands.GET_DATE_TIME:
		currentDateTime := time.Now().Format("02012006150405")
		resp := commands.BuildCommandResponse("0", currentDateTime)
		conn.Write(resp)
		log.Println("Responded to GET_DATE_TIME with current time:", currentDateTime)
	case commands.SET_DATE_TIME:
		currentDateTime := cmd.Args[0]
		resp := commands.BuildCommandResponse("0", currentDateTime)
		conn.Write(resp)
		log.Println("Responded to SET_DATE_TIME with new time:", currentDateTime)
	case commands.OTHR_SUP:
		resp := commands.BuildCommandResponseMultiValue("0", "1", "1", "1")
		conn.Write(resp)
		log.Println("Responded to Other Support Status")
	case commands.SRT_LV_STRM:
		resp := commands.BuildCommandResponse("0", "OK")
		conn.Write(resp)
		log.Println("Responded to SRT_LV_STRM")
		if !streamControl.IsStreaming {
			go streaming.StreamVideoFromFrames(fps, cameraNumber, codec, loop, verbose, conn, streamControl.StopLiveStreamCh, framesH264, framesH265)
			streamControl.IsStreaming = true
		}
	case commands.STP_LV_STRM:
		resp := commands.BuildCommandResponse("0", "OK")
		conn.Write(resp)
		log.Println("Responded to STP_LV_STRM")
		if streamControl.IsStreaming {
			streamControl.StopLiveStreamCh <- true
			log.Println("Stopping live stream")
			streamControl.IsStreaming = false
		}
	case commands.PLYBCK_SRCH_MNTH:
		resp := commands.BuildCommandResponseMultiValueNVR("0", commands.BuildMonthAllDaysTrue())
		conn.Write(resp)
		log.Println("Responded to PLYBCK_SRCH_MNTH")
	case commands.SEARCH_RCD_DATA:
		resp := commands.BuildSearchRecordDataResponse(cmd.Args[2], cmd.Args[3], 1)
		conn.Write(resp)
		log.Println("Responded to SEARCH_RCD_DATA")

	case commands.GET_PLY_STRM_ID:
		resp := commands.BuildCommandResponseMultiValueNVR("0", "1")
		conn.Write(resp)
		log.Println("Responded to GET_PLY_STRM_ID")
	case commands.CLR_PLY_STRM_ID:
		resp := commands.BuildCommandResponseMultiValueNVR("0", "OK")
		conn.Write(resp)
		log.Println("Responded to CLR_PLY_STRM_ID")
	case commands.PLY_RCD_STRM, commands.RSM_PLY_RCD_STRM:
		resp := commands.BuildCommandResponse("0", "OK")
		conn.Write(resp)
		if !streamControl.IsPlayback {
			go streaming.StreamVideoFromFrames(fps, cameraNumber, codec, loop, verbose, conn, streamControl.StopPlaybackCh, framesH264, framesH265)
			streamControl.IsPlayback = true
		}
		log.Println("Responded to PLY_RCD_STRM")
	case commands.STP_RCD_STRM, commands.PAUSE_RCD_STRM:
		resp := commands.BuildCommandResponseMultiValue("0")
		conn.Write(resp)
		if streamControl.IsPlayback {
			streamControl.StopPlaybackCh <- true
			log.Println("Stopping playback")
		}
		log.Println("Responded to STP_RCD_STRM")
	case commands.STEP_RCD_STRM:
		resp := commands.BuildCommandResponse("0", "OK")
		conn.Write(resp)
		log.Println("Stepping playback")
		go streaming.SendSampleIFrame(fps, cameraNumber, codec, framesH264, framesH265, conn)

	default:
		log.Printf("Unknown command: %s", cmd.Name)
	}
}

func eventLoop(conn net.Conn, did string, event utils.ChannelEvent) {
	for {
		log.Println("Sending events")
		sendEvent := commands.BuildRecieveEventRequest(did, 1, event)

		if event.ToggleEventState {
			event.EventState = !event.EventState
		}

		if _, err := conn.Write(sendEvent); err != nil {
			log.Println("Send event error:", err)
			return
		}

		time.Sleep(time.Duration(event.EventFrequency) * time.Second)
	}
}
