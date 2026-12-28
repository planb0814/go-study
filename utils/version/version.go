package version

import (
	"fmt"
	"time"
)

type VersionInfo struct {
	Major string `json:"major"`
	Minor string `json:"minor"`
	Patch string `json:"patch"`
}

func BuildVersion(version VersionInfo) string {
	dateStamp := time.Now().Format("060102")
	buildNumber := time.Now().Unix()
	return fmt.Sprintf("VR%s.%s.%s.%s.%d", version.Major, version.Minor, version.Patch, dateStamp, buildNumber)
}
