package utils

import (
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	InputFile        string       `yaml:"input"`
	NumDevices       int          `yaml:"numDevices"`
	ServerAddr       string       `yaml:"server"`
	BaseMacAddress   string       `yaml:"baseMac"`
	FPS              int          `yaml:"fps"`
	Codec            string       `yaml:"codec"`
	Loop             bool         `yaml:"loop"`
	Verbose          bool         `yaml:"verbose"`
	Model            string       `yaml:"model"`
	ProductName      string       `yaml:"product"`
	NVR              bool         `yaml:"nvr"`
	NVRChannels      int          `yaml:"channels"`
	ChannelEvent     ChannelEvent `yaml:"channelEvent"`
	TLSConfiguration TLSConfig    `yaml:"tls"`
}

type ChannelEvent struct {
	IsEnabled        bool   `yaml:"isEnabled"`
	EventType        string `yaml:"eventType"`
	EventState       bool   `yaml:"eventState"`
	ToggleEventState bool   `yaml:"toggleEventState"`
	EventFrequency   int    `yaml:"eventFrequency"`
}

type TLSConfig struct {
	IsEnabled bool   `yaml:"isEnabled"`
	CAFile    string `yaml:"caFile"`
}

// LoadConfig reads a YAML config file and unmarshals it into a Config struct
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	UpdateWithDefaultValues(&cfg)

	return &cfg, nil
}

func UpdateWithDefaultValues(conf *Config) {
	if conf.InputFile == "" {
		conf.InputFile = "videos/2MP_clock.h264"
	}
	if conf.NumDevices == 0 {
		conf.NumDevices = 1
	}
	if conf.ServerAddr == "" {
		conf.ServerAddr = "127.0.0.1:8151"
	}
	if conf.FPS == 0 {
		conf.FPS = 25
	}
	if conf.Codec == "" {
		conf.Codec = "h264"
	}
	if conf.Model == "" {
		conf.Model = "CIDR20FL60CW-S"
	}
	if conf.ProductName == "" {
		conf.ProductName = "Matrix IP Camera"
	}
	if conf.NVRChannels == 0 {
		conf.NVRChannels = 2
	}
	if !conf.NVR {
		conf.NVR = false
	}
	if conf.NVRChannels == 0 {
		conf.NVRChannels = 2
	}
	if conf.BaseMacAddress == "" {
		conf.BaseMacAddress = "99:99:99:99:99:00"
	}
}
