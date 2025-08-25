package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mx-playground/virtual-ci-device/devices"
	"github.com/mx-playground/virtual-ci-device/streaming"
)

func main() {
	inputFile := flag.String("input", "videos/2MP_clock.h264", "Input H.264/H.265 file path")
	numDevices := flag.Int("numDevices", 1, "Number of virtual devices to run")
	serverAddr := flag.String("server", "127.0.0.1:8151", "TCP server address")
	fps := flag.Int("fps", 25, "Frames per second")
	codec := flag.String("codec", "h264", "Codec type: h264 or h265")
	loop := flag.Bool("loop", true, "Loop the video file")
	verbose := flag.Bool("verbose", false, "Verbose output")
	model := flag.String("model", "CIDR20FL60CW-S", "Camera model")
	productName := flag.String("product", "Matrix IP Camera", "Product name")

	nvr := flag.Bool("nvr", false, "Run as Virtual NVR instead of camera")
	events := flag.Bool("events", false, "Enable generating events")
	nvrChannels := flag.Int("channels", 2, "Number of Cameras per NVR (Channel)")

	flag.Parse()

	if *inputFile == "" {
		log.Fatal("Please specify input file with -input flag")
	}

	log.Printf("Starting %d virtual devices connecting to server: %s", *numDevices, *serverAddr)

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
	for i := 1; i <= *numDevices; i++ {
		if *codec == "h264" {
			if *nvr {
				go devices.RunVirtualNVR(i, *serverAddr, *fps, *codec, *loop, *verbose, *model, *productName, framesH264, nil, *events, *nvrChannels)
			} else {
				go devices.RunVirtualCamera(i, *serverAddr, *fps, *codec, *loop, *verbose, *model, *productName, framesH264, nil)
			}
		} else {
			if *nvr {
				go devices.RunVirtualNVR(i, *serverAddr, *fps, *codec, *loop, *verbose, *model, *productName, nil, framesH265, *events, *nvrChannels)
			} else {
				go devices.RunVirtualCamera(i, *serverAddr, *fps, *codec, *loop, *verbose, *model, *productName, nil, framesH265)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}

	if *nvr {
		fmt.Println("Running as Virtual NVR")
	} else {
		log.Printf("All %d virtual devices started", *numDevices)
	}

	<-sigs // Wait for termination signal
	fmt.Println("Terminating gracefully...")
}
