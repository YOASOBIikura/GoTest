package syntax

import (
	"errors"
	"strconv"
	"strings"
)

func ParseInt(text string) (int, error) {
	// TODO: 解析十进制整数并处理错误。
	if text == "" {
		return 0, errors.New("empty input")
	}
	res, err := strconv.ParseInt(strings.TrimSpace(text), 10, strconv.IntSize)
	if err != nil {
		return 0, err
	}
	return int(res), nil
}
