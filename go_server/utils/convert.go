package utils

import "strconv"

// AtoiDefault 字符串转int，失败返回默认值
func AtoiDefault(s string, def int) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return i
}
