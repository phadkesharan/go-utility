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
	"github.com/mx-playground/virtual-ci-device/utils"
)

func main() {
	configFile := flag.String("config", "config.yml", "Path to config file")
	flag.Parse()

	conf, err := utils.LoadConfig(*configFile)

	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	if conf.InputFile == "" {
		log.Fatal("Please specify input file with -input flag")
	}

	log.Printf("Starting %d virtual devices connecting to server: %s", conf.NumDevices, conf.ServerAddr)

	// Parse NAL units and group into frames at startup
	var framesH264 [][]streaming.NALUnitH264
	var framesH265 [][]streaming.NALUnitH265

	framesH264, framesH265, err = streaming.ReadFileandParseNALUnits(&conf.InputFile, &conf.Codec)
	if err != nil {
		log.Fatalf("Failed to read and parse NAL units: %v", err)
		return
	}

	// Setup signal handling
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)

	// Start each virtual camera in a separate goroutine
	for i := 1; i <= conf.NumDevices; i++ {
		if conf.Codec == "h264" {
			if conf.NVR {
				go devices.RunVirtualNVR(i, conf.ServerAddr, conf.FPS, conf.Codec, conf.Loop, conf.Verbose, conf.Model, conf.ProductName, framesH264, nil, conf.NVRChannels, conf.BaseMacAddress, conf.ChannelEvent)
			} else {
				go devices.RunVirtualCamera(i, conf.ServerAddr, conf.FPS, conf.Codec, conf.Loop, conf.Verbose, conf.Model, conf.ProductName, framesH264, nil)
			}
		} else {
			if conf.NVR {
				go devices.RunVirtualNVR(i, conf.ServerAddr, conf.FPS, conf.Codec, conf.Loop, conf.Verbose, conf.Model, conf.ProductName, nil, framesH265, conf.NVRChannels, conf.BaseMacAddress, conf.ChannelEvent)
			} else {
				go devices.RunVirtualCamera(i, conf.ServerAddr, conf.FPS, conf.Codec, conf.Loop, conf.Verbose, conf.Model, conf.ProductName, nil, framesH265)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}

	if conf.NVR {
		fmt.Println("Running as Virtual NVR")
	} else {
		log.Printf("All %d virtual devices started", conf.NumDevices)
	}

	<-sigs // Wait for termination signal
	fmt.Println("Terminating gracefully...")
}
