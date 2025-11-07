package version

import (
	"fmt"
	"regexp"
)

type Condition struct {
	Operator string
	Version  string
}

func ParseCondition(condition string) (*Condition, error) {
	if condition == "" {
		return &Condition{Operator: "==", Version: "*"}, nil
	}

	// Операторы сопоставления: >=, <=, >, <. ==, =
	re := regexp.MustCompile(`^(>=|<=|>|<|==|=)?\s*([\d.]+)$`)
	matches := re.FindStringSubmatch(condition)

	if matches == nil {
		return nil, fmt.Errorf("invalid version condition: %s", condition)
	}

	operator := matches[1]
	version := matches[2]

	if operator == "" || operator == "=" {
		operator = "=="
	}

	return &Condition{
		Operator: operator,
		Version:  version,
	}, nil
}
