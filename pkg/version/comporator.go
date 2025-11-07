package version

import (
	"strconv"
	"strings"
)

func CompareVersions(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	maxLen := len(parts1)
	if len(parts1) > maxLen {
		maxLen = len(parts1)
	}

	for i := 0; i < maxLen; i++ {
		var part1, part2 int
		if i < len(parts1) {
			part1, _ = strconv.Atoi(parts1[i])
		}
		if i < len(parts2) {
			part2, _ = strconv.Atoi(parts2[i])
		}

		if part1 > part2 {
			return 1
		}

		if part1 < part2 {
			return -1
		}
	}

	return 0
}

func CheckVersionCondition(version string, condition *Condition) bool {
	if condition.Operator == "==" && condition.Version == "*" {
		return true
	}

	comparison := CompareVersions(version, condition.Version)

	switch condition.Operator {
	case ">":
		return comparison > 0
	case ">=":
		return comparison >= 0
	case "<":
		return comparison < 0
	case "<=":
		return comparison <= 0
	case "==":
		return comparison == 0
	default:
		return false
	}
}
