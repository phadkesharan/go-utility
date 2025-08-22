package streaming

import (
	"bytes"
	"encoding/binary"
	"io"
	"log"
	"net"
	"os"
	"time"
)

type MediaHeader struct {
	MagicCode          uint32   // 4 bytes - Protocol identifier
	HeaderVersion      uint8    // 1 byte - Header format version
	ProductType        uint8    // 1 byte - Product/device type
	MediaFrmLen        uint32   // 4 bytes - Media data length
	TimeStampSec       uint32   // 4 bytes - Timestamp seconds
	TimeStampMsec      uint16   // 2 bytes - Timestamp milliseconds
	Blank              uint8    // 1 byte - Reserved for future use
	StreamType         uint8    // 1 byte - Stream type identifier // 0: Video, 1: Audio, 2: Invalid
	CodecType          uint8    // 1 byte - Video codec (H.264/H.265)
	FPS                uint8    // 1 byte - Frames per second
	FrmType            uint8    // 1 byte - Frame type (I/P/B)
	VidResolution      uint8    // 1 byte - Video resolution code
	VidFormat          uint8    // 1 byte - Video format
	ScanType           uint8    // 1 byte - Progressive/Interlaced
	PlayBackStatus     uint8    // 1 byte - Playback status
	VidLoss            uint8    // 1 byte - Video loss indicator
	AudSampleFrq       uint16   // 2 bytes - Audio sample frequency
	PlaybackSynNum     uint8    // 1 byte - Playback sync number
	ReserveByte        [4]uint8 // 4 bytes - Reserved                    |
	PreReserveMediaLen uint32   // 4 bytes - Pre-reserved media length   | Total 8 bytes reserved
	CameraSeqNo        uint16   // 2 bytes - Camera sequence number
	FrameHeaderSize    uint8    // 1 byte - Size of the frame header (40 bytes)
}

// StreamVideoFromFrames streams video using pre-parsed frames (H264 or H265).
func StreamVideoFromFrames(
	fps, cameraNumber int,
	codec string,
	loop, verbose bool,
	conn net.Conn,
	stopLiveStreamCh chan bool,
	framesH264 [][]NALUnitH264,
	framesH265 [][]NALUnitH265,
) {
	frameDuration := time.Duration(1000/fps) * time.Millisecond
	frameNum := 0

	for {
		var totalFrames int
		if codec == "h264" {
			totalFrames = len(framesH264)
		} else {
			totalFrames = len(framesH265)
		}
		startTime := time.Now()

		for i := 0; i < totalFrames; i++ {
			currentFrameNum := frameNum + i
			var frameType uint8
			var frameData bytes.Buffer
			var nalsCount int

			if codec == "h264" {
				frame := framesH264[i]
				frameType = DetermineFrameTypeH264(frame)
				for _, nal := range frame {
					frameData.Write(nal.Data)
				}
				nalsCount = len(frame)
			} else {
				frame := framesH265[i]
				frameType = DetermineFrameTypeH265(frame)
				for _, nal := range frame {
					frameData.Write(nal.Data)
				}
				nalsCount = len(frame)
			}

			frameTime := startTime.Add(time.Duration(currentFrameNum) * frameDuration)
			header := MediaHeader{
				MagicCode:          0x000001ff,
				HeaderVersion:      1,
				ProductType:        2,
				MediaFrmLen:        uint32(frameData.Len()) + 40,
				TimeStampSec:       uint32(frameTime.Unix()),
				TimeStampMsec:      uint16(frameTime.Nanosecond() / 1e6),
				Blank:              0xff,
				StreamType:         0,
				CodecType:          map[string]uint8{"h264": 2, "h265": 5}[codec],
				FPS:                uint8(fps),
				FrmType:            frameType,
				VidResolution:      5,
				VidFormat:          1,
				ScanType:           0,
				PlayBackStatus:     0,
				VidLoss:            0,
				AudSampleFrq:       48000,
				PlaybackSynNum:     0,
				ReserveByte:        [4]uint8{},
				PreReserveMediaLen: 0,
				CameraSeqNo:        uint16(cameraNumber),
				FrameHeaderSize:    40,
			}

			var packet bytes.Buffer
			binary.Write(&packet, binary.LittleEndian, header)
			packet.Write(frameData.Bytes())
			_, err := conn.Write(packet.Bytes())
			if err != nil {
				log.Printf("Error sending frame: %v", err)
				return
			}
			if verbose || frameType == 0 {
				frameTypeStr := map[uint8]string{0: "I-frame", 1: "P-frame", 2: "B-frame"}[frameType]
				log.Printf("Sent frame %d: %s, %d bytes, %d NAL units", currentFrameNum, frameTypeStr, frameData.Len(), nalsCount)
			}

			select {
			case <-stopLiveStreamCh:
				log.Println("Received stop signal, stopping stream")
				return
			default:
			}

			time.Sleep(frameDuration)
		}

		frameNum += totalFrames
		if !loop {
			break
		}
	}
	log.Printf("Streaming completed. Total frames sent: %d", frameNum)
}

func ReadFileandParseNALUnits(inputFile *string, codec *string) ([][]NALUnitH264, [][]NALUnitH265, error) {
	// Parse NAL units and group into frames at startup
	var framesH264 [][]NALUnitH264
	var framesH265 [][]NALUnitH265
	var err error

	file, err := os.Open(*inputFile)
	if err != nil {
		log.Fatalf("Failed to open input file: %v", err)
		return nil, nil, err
	}
	defer file.Close()

	if *codec == "h264" {
		nalUnitsH264, err := ParseNALUnitsH264(file)
		if err != nil && err != io.EOF {
			log.Fatalf("Failed to parse H264 NAL units: %v", err)
			return nil, nil, err
		}
		framesH264 = GroupNALUnitsIntoFramesH264(nalUnitsH264)
		log.Printf("Parsed %d H264 NAL units into %d frames", len(nalUnitsH264), len(framesH264))
	} else {
		nalUnitsH265, err := ParseNALUnitsH265(file)
		if err != nil && err != io.EOF {
			log.Fatalf("Failed to parse H265 NAL units: %v", err)
			return nil, nil, err
		}
		framesH265 = GroupNALUnitsIntoFramesH265(nalUnitsH265)
		log.Printf("Parsed %d H265 NAL units into %d frames", len(nalUnitsH265), len(framesH265))
	}

	return framesH264, framesH265, nil

}

// SendSampleIFrame searches for the first I-frame and sends it via the provided connection.
func SendSampleIFrame(
	fps, cameraNumber int,
	codec string,
	framesH264 [][]NALUnitH264,
	framesH265 [][]NALUnitH265,
	conn net.Conn,
) {
	var totalFrames int
	if codec == "h264" {
		totalFrames = len(framesH264)
	} else {
		totalFrames = len(framesH265)
	}

	// Search for the first I-frame
	for i := 0; i < totalFrames; i++ {
		var frameType uint8
		var frameData bytes.Buffer

		if codec == "h264" {
			frame := framesH264[i]
			frameType = DetermineFrameTypeH264(frame)
			if frameType == 0 { // I-frame found
				for _, nal := range frame {
					frameData.Write(nal.Data)
				}
			}
		} else {
			frame := framesH265[i]
			frameType = DetermineFrameTypeH265(frame)
			if frameType == 0 { // I-frame found
				for _, nal := range frame {
					frameData.Write(nal.Data)
				}
			}
		}

		// If we found an I-frame, create and return the packet
		if frameType == 0 {
			currentTime := time.Now()
			header := MediaHeader{
				MagicCode:          0x000001ff,
				HeaderVersion:      1,
				ProductType:        2,
				MediaFrmLen:        uint32(frameData.Len()) + 40,
				TimeStampSec:       uint32(currentTime.Unix()),
				TimeStampMsec:      uint16(currentTime.Nanosecond() / 1e6),
				Blank:              0xff,
				StreamType:         0,
				CodecType:          map[string]uint8{"h264": 2, "h265": 5}[codec],
				FPS:                uint8(fps),
				FrmType:            frameType,
				VidResolution:      5,
				VidFormat:          1,
				ScanType:           0,
				PlayBackStatus:     0,
				VidLoss:            0,
				AudSampleFrq:       48000,
				PlaybackSynNum:     0,
				ReserveByte:        [4]uint8{},
				PreReserveMediaLen: 0,
				CameraSeqNo:        uint16(cameraNumber),
				FrameHeaderSize:    40,
			}

			var packet bytes.Buffer
			binary.Write(&packet, binary.LittleEndian, header)
			packet.Write(frameData.Bytes())

			_, err := conn.Write(packet.Bytes())
			if err != nil {
				log.Printf("Error sending sample I-frame: %v", err)
				return
			}

			log.Printf("Sample I-frame sent: %d bytes, codec: %s, camera: %d, fps: %d",
				frameData.Len(), codec, cameraNumber, fps)

			return
		}
	}

	log.Printf("No I-frame found in the provided frames for codec: %s", codec)
}
