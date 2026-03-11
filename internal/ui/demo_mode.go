package ui

import "os"

func isAutoInterviewDemo() bool {
	return os.Getenv("SPECIT_AUTO_INTERVIEW") == "1"
}
