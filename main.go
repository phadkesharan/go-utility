package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/phadkeSharanMatrixComsec/mx-mediamtx/VirtualCICamera/streaming"
)

// randomMAC generates a random MAC address string
func randomMAC() string {
	b := make([]byte, 4)
	// Set the first byte to a locally administered address (LAA)
	b[0] = 0x02
	for i := 1; i < 4; i++ {
		b[i] = byte(time.Now().UnixNano() >> (8 * i) % 0xFF)
	}
	return fmt.Sprintf("99:99:%02x:%02x:%02x:%02x", b[0], b[1], b[2], b[3])
}

func getSequentialMAC(n int) string {
	return fmt.Sprintf("99:99:99:99:99:%02x", n)
}

type StreamControl struct {
	readyToReceiveCommandCh chan bool
	stopLiveStreamCh        chan bool
	stopPlaybackCh          chan bool
	isStreaming             bool
	isPlayback              bool
}

var currentDateTime string

func main() {
	// inputFile := flag.String("input", "videos/demo.h264", "Input H.264/H.265 file path")
	// inputFile := flag.String("input", "videos/2MP_small_clock.h264", "Input H.264/H.265 file path")
	inputFile := flag.String("input", "videos/2MP_clock.h264", "Input H.264/H.265 file path")
	// inputFile := flag.String("input", "/home/sharanphadke/Downloads/Codecs/h265/output_noB.hevc", "Input H.264/H.265 file path")

	numCameras := flag.Int("numCameras", 1, "Number of virtual cameras to run")
	// serverAddr := flag.String("server", "192.168.27.203:8151", "TCP server address")
	// serverAddr := flag.String("server", "192.168.27.203:9151", "TCP server address")
	// serverAddr := flag.String("server", "192.168.27.173:8151", "TCP server address")
	serverAddr := flag.String("server", "127.0.0.1:8151", "TCP server address")
	fps := flag.Int("fps", 25, "Frames per second")
	codec := flag.String("codec", "h264", "Codec type: h264 or h265")
	loop := flag.Bool("loop", true, "Loop the video file")
	verbose := flag.Bool("verbose", false, "Verbose output")
	model := flag.String("model", "CIDR20FL60CW-S", "Camera model")
	productName := flag.String("product", "Matrix IP Camera", "Product name")
	nvr := flag.Bool("nvr", false, "Run as Virtual NVR instead of camera")
	flag.Parse()

	if *inputFile == "" {
		log.Fatal("Please specify input file with -input flag")
	}

	log.Printf("Starting %d virtual cameras connecting to server: %s", *numCameras, *serverAddr)

	// Parse NAL units and group into frames at startup
	var framesH264 [][]streaming.NALUnitH264
	var framesH265 [][]streaming.NALUnitH265

	framesH264, framesH265, err := streaming.ReadFileandParseNALUnits(inputFile, codec)
	if err != nil {
		log.Fatalf("Failed to read and parse NAL units: %v", err)
		return
	}

	// Setup signal handling
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)

	// Start each virtual camera in a separate goroutine
	for i := 1; i <= *numCameras; i++ {
		if *codec == "h264" {
			if *nvr {
				go runVirtualNVR(i, *serverAddr, *fps, *codec, *loop, *verbose, *model, *productName, framesH264, nil)
			} else {
				go runVirtualCamera(i, *serverAddr, *fps, *codec, *loop, *verbose, *model, *productName, framesH264, nil)
			}
		} else {
			if *nvr {
				go runVirtualNVR(i, *serverAddr, *fps, *codec, *loop, *verbose, *model, *productName, framesH264, nil)
			} else {
				go runVirtualCamera(i, *serverAddr, *fps, *codec, *loop, *verbose, *model, *productName, nil, framesH265)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}

	if *nvr {
		fmt.Println("Running as Virtual NVR")
	} else {
		log.Printf("All %d virtual cameras started", *numCameras)
	}

	<-sigs // Wait for termination signal
	fmt.Println("Terminating gracefully...")
}
