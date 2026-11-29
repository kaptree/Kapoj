package gamification

import (
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
)

var achievementCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{1,63}$`)

func validateText(field, value string, minLen, maxLen int) error {
	if !utf8.ValidString(value) {
		return httpx.ErrValidation(field + "包含无效字符")
	}
	length := utf8.RuneCountInString(value)
	if length < minLen {
		return httpx.ErrValidation(field + "不能为空")
	}
	if length > maxLen {
		return httpx.ErrValidation(field + "不能超过 " + strconv.Itoa(maxLen) + " 个字符")
	}
	return nil
}
