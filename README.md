# Virtual CI Device

A Go-based virtual camera and NVR (Network Video Recorder) simulator for testing and development. This tool can simulate multiple virtual cameras streaming H.264/H.265 video files to SAMAS Recording server, or act as a virtual NVR.

## Features
- Simulate multiple virtual cameras streaming video
- Supports H.264 and H.265 codecs
- Loop video files for continuous streaming
- Virtual NVR mode
- Events support with virtual NVR
- Customizable camera model and product name
- Adjustable FPS and verbose logging

## Directory Structure
```
.
├── camera.go
├── go.mod
├── main.go
├── nvr.go
├── commands/
│   ├── commands.go
│   ├── nvr_commands.go
│   └── playback_commands.go
├── streaming/
│   ├── codecH264.go
│   ├── codecH265.go
│   └── stream.go
├── videos/
│   ├── *.h264, *.h265, *.mp4 (sample video files)
└── README.md
```

## Getting Started

### Prerequisites
- Go 1.18 or later

### Installation
Clone the repository:
```sh
git clone https://github.com/mx-playground/virtual-ci-device.git
cd virtual-ci-device
```

### Usage
Run the virtual camera(s) or NVR:
```sh
go run . [flags]
```

#### Common Flags
- `-input`        : Path to input video file (H.264/H.265)
- `-numDevices`   : Number of virtual Devices to run (default: 1) (Camera/NVR)
- `-server`       : SAMAS Recording Server address (default: 127.0.0.1:8151)
- `-fps`          : Frames per second (default: 25)
- `-codec`        : Codec type: h264 or h265 (default: h264)
- `-loop`         : Loop the video file (default: true)
- `-verbose`      : Verbose output (default: false)
- `-model`        : Camera model (default: CIDR20FL60CW-S)
- `-product`      : Product name (default: Matrix IP Camera)
- `-nvr`          : Run as Virtual NVR instead of camera (default: false)
- `-events`       : enable generating events for NVR (Periodic Motion Detection on/off event) (default false)
- `-channels`     : NVR channels Number of cameras configured per NVR (default 2)

Get supported Flags with help:
```sh
go run . -help
```

Build Standalone executable:
```sh
go build .
```

Run executable:
```sh
.\virtual-ci-device.exe [flags]
```

#### Example
Simulate 2 virtual cameras streaming an H.264 file:
```sh
go run . -input videos/2MP_clock.h264 -numDevices 2 -server 127.0.0.1:8151 -fps 25 -codec h264 -loop
```

Run as a virtual NVR:
```sh
go run . -input videos/2MP_clock.h264 -nvr
```

Run 2 NVRs 5 Cameras per NVR with events:
```sh
go run . -input videos/2MP_clock.h264 -numDevices 2 -nvr -events -channels 5
```

## Video Files
Sample video files are provided in the `videos/` directory. You can add your own H.264/H.265 files for testing.