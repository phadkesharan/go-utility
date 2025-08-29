package commands

import (
	"bytes"
	"fmt"
	"strconv"
	"time"

	"github.com/mx-playground/virtual-ci-device/utils"
)

const (
	SOI = byte(28)
	EOI = byte(29)
)

const (
	HEALTH_STS      = "HEALTH_STS"
	OTHR_SUP        = "OTHR_SUP"
	RCV_EVT         = "RCV_EVT"
	SEARCH_RCD_DATA = "SEARCH_RCD_DATA"
)

type CommandNVR struct {
	Name      string
	SessionID int
	Args      []string
}

// Login Request
func BuildLoginRequestNVR(mac, product, model string, nvrChannels int) []byte {
	var buf bytes.Buffer
	buf.WriteByte(SOM)
	buf.WriteString(REG_LOG)
	buf.WriteByte(FSP)

	// Fields as per contract
	fields := []string{
		"000",                            // 1. Device Type resp (3)
		"000000",                         // 2. Session ID (6)
		"08",                             // 3. Software Version (2)
		"09",                             // 4. Software Revision (2)
		"04",                             // 5. Comm Version (2)
		"22",                             // 6. Comm Revision (2)
		"08",                             // 7. Response Time (2)
		"00",                             // 8. KLV Time (2)
		fmt.Sprintf("%02d", nvrChannels), // 9. Max Cameras (2)
		"00",                             // 10. Max Analog Cameras (2)
		"16",                             // 11. Max IP Cameras (2)
		"00",                             // 12. Configured Analog Cameras (2)
		"00",                             // 13. Configured IP Cameras (2)
		"02",                             // 14. Max Sensor Input (2)
		"01",                             // 15. Max Alarm Output (2)
		"01",                             // 16. Max Audio In (2)
		"1",                              // 17. Max Audio Out (1)
		"2",                              // 18. No of HDD (1)
		"2",                              // 19. No of NDD (1)
		"2",                              // 20. No of LAN (1)
		"2",                              // 21. VGA Port (1)
		"1",                              // 22. HDMI1 (1)
		"0",                              // 23. HDMI2 (1)
		"0",                              // 24. CVBS Main (1)
		"0",                              // 25. CVBS Spot (1)
		"0",                              // 26. CVBS Spot Analog (1)
		"0",                              // 27. PTZ for Analog (1)
		"3",                              // 28. USB Ports (1)
		"2",                              // 29. Main Stream Analog Resolution (1)
		"0",                              // 30. Sub Stream Analog Resolution (1)
		"0",                              // 31. Video Standard (1)
		"0000",                           // 32. Max Encoding Capacity (4)
		"0000",                           // 33. Max Decoding Capacity (4)
		"0",                              // 34. Disk Checking Status (1)
		"0",                              // 35. Login User Type (1)
		mac,                              // 36. MAC Address (Packed, 12)
		product,                          // 37. Product Variant (2)
		"0000",                           // 38. Reserved (4)
	}
	for _, f := range fields {
		buf.WriteString(f)
	}
	buf.WriteByte(FSP)
	buf.WriteByte(EOM)
	return buf.Bytes()
}

func ParseCommandNVR(data []byte) CommandNVR {
	parts := bytes.Split(data, []byte{FSP})
	if len(parts) < 3 {
		return CommandNVR{"", 0, nil}
	}
	sessionID, _ := strconv.Atoi(string(parts[1]))
	name := string(parts[2])
	var args []string
	for i := 3; i < len(parts)-1; i++ {
		args = append(args, string(parts[i]))
	}
	return CommandNVR{name, sessionID, args}
}

func BuildCommandResponseMultiValueNVR(values ...string) []byte {
	var buf bytes.Buffer
	buf.WriteByte(SOM)
	buf.WriteString(RPL_CMD)
	buf.WriteByte(FSP)
	buf.WriteString(values[0])
	buf.WriteByte(FSP)
	buf.WriteByte(SOI)

	if values[1] != "" {
		for _, v := range values {
			buf.WriteString(v)
			buf.WriteByte(FSP)
		}
	}

	buf.WriteByte(EOI)
	buf.WriteByte(EOM)
	return buf.Bytes()
}

func BuildSearchRecordDataResponse(startTime string, endTime string, numberOfIndex int) []byte {
	var buf bytes.Buffer
	buf.WriteByte(SOM)
	buf.WriteString(RPL_CMD)
	buf.WriteByte(FSP)
	buf.WriteString("0")
	buf.WriteByte(FSP)

	for i := 0; i < numberOfIndex; i++ {
		buf.WriteByte(SOI)
		searchPlaybackDataIndex := BuildSearchRecordResponseIndex(i, startTime, endTime, i+1, 1, 0, 0, 0)
		buf.Write(searchPlaybackDataIndex)
		buf.WriteByte(EOI)
	}

	buf.WriteByte(EOM)
	return buf.Bytes()
}

func BuildSearchRecordResponseIndex(indexNumber int, start, end string, cameraNo, recType, overlap, hdd, partition int) []byte {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("%d", indexNumber))
	buf.WriteByte(FSP)

	// Start Time (14 chars, DDMMYYYYHHMISS)
	buf.WriteString(start)
	buf.WriteByte(FSP)

	// End Time (14 chars, DDMMYYYYHHMISS)
	buf.WriteString(end)
	buf.WriteByte(FSP)

	// Camera No. (2 chars, zero-padded)
	buf.WriteString(fmt.Sprintf("%02d", cameraNo))
	buf.WriteByte(FSP)

	// Type (2 chars, zero-padded)
	buf.WriteString(fmt.Sprintf("%02d", recType))
	buf.WriteByte(FSP)

	// Overlap Indicator (3 chars, zero-padded)
	buf.WriteString(fmt.Sprintf("%03d", overlap))
	buf.WriteByte(FSP)

	// HDD Indicator (2 chars, zero-padded)
	buf.WriteString(fmt.Sprintf("%02d", hdd))
	buf.WriteByte(FSP)

	// HDD Partition (1 char)
	buf.WriteString(fmt.Sprintf("%1d", partition))
	buf.WriteByte(FSP)
	return buf.Bytes()
}

func BuildRecieveEventRequest(did string, numEvents int, event utils.ChannelEvent) []byte {
	var buf bytes.Buffer
	buf.WriteByte(SOM)
	buf.WriteString(RCV_EVT)
	buf.WriteByte(FSP)

	// Status
	buf.WriteString("0")
	buf.WriteByte(FSP)

	// DID
	buf.WriteString(did)
	buf.WriteByte(FSP)

	// Multiple events encapsulated as SOI ... EOI blocks
	for i := 0; i < numEvents; i++ {
		buf.WriteByte(SOI)

		// DATE_TIME (14 chars, e.g., DDMMYYYYHHMISS)
		// Current time
		currentDateTime := time.Now().Format("02012006150405")
		buf.WriteString(currentDateTime)
		buf.WriteByte(FSP)

		// EVT_TYPE Device
		// Camera event 1
		buf.WriteString("1")
		buf.WriteByte(FSP)

		// EVT
		// Channel events Event ID
		buf.WriteString(getChannelEventID(event.EventType))
		buf.WriteByte(FSP)

		// INPUT_NO (2 chars, zero-padded)
		buf.WriteString(fmt.Sprintf("%02d", i+1))
		buf.WriteByte(FSP)

		// STATE
		if event.EventState {
			buf.WriteString("1")
		} else {
			buf.WriteString("0")
		}
		buf.WriteByte(FSP)

		// Advance_Detail (can be empty)
		buf.WriteString("0")
		buf.WriteByte(FSP)

		buf.WriteByte(EOI)
	}

	buf.WriteByte(EOM)
	return buf.Bytes()
}

func getChannelEventID(eventType string) string {
	switch eventType {
	case "Motion_Detection":
		return "1"
	case "View_Tamper":
		return "2"
	case "Connectivity":
		return "9"
	case "TripWire":
		return "15"
	case "Intrusion":
		return "16"
	case "AudioException":
		return "17"
	case "PresetPositionChange":
		return "19"
	default:
		return "0"
	}
}
