package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func ValidateCronScheduleAtLeastDaily(cronExpr string) error {
	fields := strings.Fields(cronExpr)
	if len(fields) != 6 {
		return fmt.Errorf("cron must have exactly 6 fields (second minute hour day month weekday), got %d", len(fields))
	}

	// 验证秒字段（必须是固定整数）
	if err := validateFixedField(fields[0], "second", 0, 59); err != nil {
		return err
	}

	// 验证分字段（必须是固定整数）
	if err := validateFixedField(fields[1], "minute", 0, 59); err != nil {
		return err
	}

	// 验证时字段（必须是固定整数）
	if err := validateFixedField(fields[2], "hour", 0, 23); err != nil {
		return err
	}

	return nil
}

// 验证字段是否为固定整数值
func validateFixedField(field, name string, min, max int) error {
	// 使用正则检查是否为纯数字
	if !regexp.MustCompile(`^\d+$`).MatchString(field) {
		return fmt.Errorf("%s field must be a single integer, got '%s'", name, field)
	}

	val, err := strconv.Atoi(field)
	if err != nil {
		return fmt.Errorf("%s field: invalid integer '%s'", name, field)
	}

	if val < min || val > max {
		return fmt.Errorf("%s field: value %d out of range [%d-%d]", name, val, min, max)
	}

	return nil
}
