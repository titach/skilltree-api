package services

import "strconv"

func ProgressStatus(progress int) string {
	if progress == 0 {
		return "locked"
	}
	if progress < 100 {
		return "in progress " + strconv.Itoa(progress) + " %"
	}
	return "Done"
}