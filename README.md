# Virtual CI Device

A Go-based virtual camera and NVR (Network Video Recorder) simulator for testing and development. This tool can simulate multiple virtual cameras streaming H.264/H.265 video files to SAMAS Recording server, or act as a virtual NVR.

## Features
- Simulate multiple virtual cameras streaming video
- Supports H.264 and H.265 codecs
- Loop video files for continuous streaming
- Virtual NVR mode
- Customizable Events support with virtual NVR
- Customizable camera model and product name
- Adjustable FPS and verbose logging
- TLS Support

## Directory Structure
```
.
├── commands/
│   ├── commands.go
│   ├── nvr_commands.go
│   └── playback_commands.go
├── devices/
│   ├── camera.go
│   └── nvr.go
├── scripts/
│   └── cross-build.ps1
├── streaming/
│   ├── codecH264.go
│   ├── codecH265.go
│   └── stream.go
├── utils/
│   ├── config.go
│   ├── types.go
│   └── utils.go
├── videos/
│   ├── 2MP_clock_hevc.h265
│   └── 2MP_clock.h264
├── config.yml
├── go.mod
├── go.sum
├── main.go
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

The application is configured via a YAML config file (default: [config.yml](cci:7://file:///c:/Users/sharan.phadke/Documents/Projects/VirtualCIDevice/config.yml:0:0-0:0)). You can specify a different config file path using the `-config` flag.

### Running the Virtual CI Device

Run the virtual camera(s) or NVR with the default config file:

```sh
go run . -config config.yml
```

Build Standalone executable:
```sh
go build .
```

Run executable:
```sh
.\virtual-ci-device.exe [flags]
```

### Configuration File Options

The config file supports the following options:

- **input** (`string`): Path to input video file (H.264/H.265)
- **numDevices** (`int`): Number of virtual devices to run (cameras or NVRs)
- **server** (`string`): SAMAS Recording Server address *(default: `127.0.0.1:8151`)*
- **baseMac** (`string`): Base MAC address for virtual devices
- **fps** (`int`): Frames per second *(default: `25`)*
- **codec** (`string`): Codec type: `h264` or `h265` *(default: `h264`)*
- **loop** (`bool`): Loop the video file *(default: `true`)*
- **verbose** (`bool`): Verbose output *(default: `false`)*
- **model** (`string`): Camera model *(default: `CIDR20FL60CW-S`)*
- **product** (`string`): Product name *(default: `Matrix IP Camera`)*
- **nvr** (`bool`): Run as Virtual NVR instead of camera *(default: `false`)*
- **channels** (`int`): Number of cameras configured per NVR *(default: `2`)*
- **channelEvent** (`object`): Event configuration for NVR channels:
  - **isEnabled** (`bool`): Enable events *(default: `false`)*
  - **eventType** (`string`): Event type (e.g., `TripWire`)
  - **eventState** (`bool`): Initial event state
  - **toggleEventState** (`bool`): Toggle event state periodically
  - **eventFrequency** (`int`): Frequency of event toggling 
- **tls**:
  - **isEnabled** (`bool`): Enable TLS *(default: `false`)*
  - **caFile** (`string`): CA file for TLS verification

#### NVR Channel Event types

The following event types are supported for NVR channels:

| Event Type | ID | Description |
|------------|----| ------------|
| Motion_Detection | 1 | Motion detection events |
| View_Tamper | 2 | Camera tampering events |
| Connectivity | 9 | Device connectivity events |
| TripWire | 15 | Trip wire crossing events |
| Intrusion | 16 | Intrusion detection events |
| AudioException | 17 | Audio anomaly events |
| PresetPositionChange | 19 | PTZ preset position change events |

## Video Files
Sample video files are provided in the `videos/` directory. You can add your own H.264/H.265 files for testing.