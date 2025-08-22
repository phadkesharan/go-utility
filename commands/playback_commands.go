package commands

import (
	"strings"
)

const (
	PLYBCK_SRCH_DAY  = "PLYBCK_SRCH_DAY"
	PLYBCK_SRCH_MNTH = "PLYBCK_SRCH_MNTH"
	GET_PLY_STRM_ID  = "GET_PLY_STRM_ID"
	PLY_RCD_STRM     = "PLY_RCD_STRM"
	STP_RCD_STRM     = "STP_RCD_STRM"
	PAUSE_RCD_STRM   = "PAUSE_RCD_STRM"
	STEP_RCD_STRM    = "STEP_RCD_STRM"
	RSM_PLY_RCD_STRM = "RSM_PLY_RCD_STRM"
	CLR_PLY_STRM_ID  = "CLR_PLY_STRM_ID"
)

func BuildMonthAllDaysTrue() string {
	return strings.Repeat("F", 8)
}

func OnesString(n int) string {
	return strings.Repeat("1", n)
}
