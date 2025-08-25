package main

import (
	"log"
	"net"
	"time"

	"github.com/mx-playground/virtual-ci-device/commands"
	"github.com/mx-playground/virtual-ci-device/streaming"
)

// runVirtualCamera runs a single virtual camera instance
func runVirtualCamera(cameraNumber int, serverAddr string, fps int, codec string, loop, verbose bool, model, productName string, framesH264 [][]streaming.NALUnitH264, framesH265 [][]streaming.NALUnitH265) {
	mac := getSequentialMAC(cameraNumber)

	log.Printf("Camera %d: Starting with MAC %s", cameraNumber, mac)

	var loginStatus int
	var did string
	var pollInterval int
	var conn net.Conn

	streamControl := StreamControl{
		readyToReceiveCommandCh: make(chan bool, 1),
		stopLiveStreamCh:        make(chan bool, 1),
		stopPlaybackCh:          make(chan bool, 1),
		isStreaming:             false,
		isPlayback:              false,
	}

	// Send REG_LOG until login is successful
	for {
		// Connect to server
		var err error
		conn, err = net.Dial("tcp", serverAddr)
		if err != nil {
			log.Printf("Camera %d: TCP connect error: %v", cameraNumber, err)
			time.Sleep(5 * time.Second)
			continue
		}

		loginReq := commands.BuildLoginRequest(mac, productName, model)
		conn.Write(loginReq)
		log.Printf("Camera %d: loginReq: %q", cameraNumber, loginReq)
		log.Printf("Camera %d: Sent REG_LOG", cameraNumber)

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

	time.Sleep(5 * time.Second) // Wait for server to process login

	// Continue long polling in background
	// Poll until status=1, then open new conn for ACK_DID and command serving
	go longPoller(conn, did, &pollInterval, streamControl.readyToReceiveCommandCh, false)

	// Wait for signal from longPoller before proceeding
	for range streamControl.readyToReceiveCommandCh {
		commandConn := ackDidAndGetStreamConn(serverAddr, did)

		if commandConn == nil {
			log.Printf("Camera %d: Failed to get command connection", cameraNumber)
			continue
		}
		waitForStreamAndServe(commandConn, streamControl, fps, cameraNumber, codec, loop, verbose, framesH264, framesH265)
	}
}

// Open new conn for ACK_DID and return new conn
func ackDidAndGetStreamConn(serverAddr, did string) net.Conn {
	streamConn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		log.Fatal("ACK_DID TCP connect error:", err)
	}
	ackDid := commands.BuildAckDid(did)
	streamConn.Write(ackDid)
	log.Println("Sent ACK_DID from new conn, ready for streaming")
	return streamConn
}

// Wait for SRT_LV_STRM command, then start streaming
func waitForStreamAndServe(conn net.Conn, streamControl StreamControl, fps, cameraNumber int, codec string, loop, verbose bool, framesH264 [][]streaming.NALUnitH264, framesH265 [][]streaming.NALUnitH265) {
	cmdBuf := make([]byte, 256)
	n, err := conn.Read(cmdBuf)
	if err != nil {
		log.Println("Error reading command:", err)
		return
	}
	cmd := commands.ParseCommand(cmdBuf[:n])
	switch cmd.Name {
	case commands.SRT_LV_STRM:
		resp := commands.BuildCommandResponse("0", "OK")
		conn.Write(resp)
		log.Println("Responded to SRT_LV_STRM")
		if !streamControl.isStreaming {
			go streaming.StreamVideoFromFrames(fps, cameraNumber, codec, loop, verbose, conn, streamControl.stopLiveStreamCh, framesH264, framesH265)
			streamControl.isStreaming = true
		}
	case commands.STP_LV_STRM:
		resp := commands.BuildCommandResponse("0", "OK")
		conn.Write(resp)
		log.Println("Responded to STP_LV_STRM")
		if streamControl.isStreaming {
			streamControl.stopLiveStreamCh <- true
			log.Println("Stopping live stream")
			streamControl.isStreaming = false
		}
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
	case commands.INC_LV_AUD:
		resp := commands.BuildCommandResponse("0", "")
		conn.Write(resp)
		log.Println("Responded to INC_LV_AUD")
	case commands.PLYBCK_SRCH_DAY:
		resp := commands.BuildCommandResponseMultiValue("0", commands.OnesString(1440), commands.OnesString(1440), commands.OnesString(1440))
		conn.Write(resp)
		log.Println("Responded to PLYBCK_SRCH_DAY")
	case commands.PLYBCK_SRCH_MNTH:
		resp := commands.BuildCommandResponseMultiValue("0", commands.BuildMonthAllDaysTrue())
		conn.Write(resp)
		log.Println("Responded to PLYBCK_SRCH_MNTH")
	case commands.GET_PLY_STRM_ID:
		resp := commands.BuildCommandResponseMultiValue("0", "1")
		conn.Write(resp)
		log.Println("Responded to GET_PLY_STRM_ID")
	case commands.CLR_PLY_STRM_ID:
		resp := commands.BuildCommandResponse("0", "OK")
		conn.Write(resp)
		log.Println("Responded to CLR_PLY_STRM_ID")
	case commands.PLY_RCD_STRM, commands.RSM_PLY_RCD_STRM:
		resp := commands.BuildCommandResponse("0", "OK")
		conn.Write(resp)
		if !streamControl.isPlayback {
			go streaming.StreamVideoFromFrames(fps, cameraNumber, codec, loop, verbose, conn, streamControl.stopPlaybackCh, framesH264, framesH265)
			streamControl.isPlayback = true
		}
		log.Println("Responded to PLY_RCD_STRM")
	case commands.STP_RCD_STRM, commands.PAUSE_RCD_STRM:
		resp := commands.BuildCommandResponseMultiValue("0")
		conn.Write(resp)
		if streamControl.isPlayback {
			streamControl.stopPlaybackCh <- true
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

// Long polling loop
func longPoller(conn net.Conn, did string, pollInterval *int, startCommandChannel chan bool, enableEvents bool) {
	eventCounter := 0
	eventFrequency := 5
	isMotionStarted := false
	for {
		pollReq := commands.BuildPollRequest(did)
		conn.Write(pollReq)
		resp := make([]byte, 256)
		n, err := conn.Read(resp)
		if err != nil {
			log.Println("Long poll error:", err)
			return
		}
		status := commands.ParsePollResponse(resp[:n])

		if enableEvents && eventCounter == eventFrequency {
			log.Println("Sending events")
			sendEvent := commands.BuildRecieveEventRequest(did, 1, !isMotionStarted)
			isMotionStarted = !isMotionStarted

			if _, err := conn.Write(sendEvent); err != nil {
				log.Println("Send event error:", err)
				return
			}
			eventCounter = 0
		}

		if status > 0 {
			log.Println("Received status=", status, ", ready for streaming")
			for range status {
				startCommandChannel <- true // Signal that we are ready to receive commands
			}
		}
		log.Printf("Long poll response: %q, status=%d", resp[:n], status)
		// Sleep for poll interval
		time.Sleep(time.Duration(*pollInterval) * time.Second)
		eventCounter++
	}
}
