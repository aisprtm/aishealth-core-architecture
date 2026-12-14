package utils

import (
	"regexp"
	"strconv"
	"sync"
)

var regexCache sync.Map

func ExtractRegex(text, pattern string) string {
	var re *regexp.Regexp

	if cachedRe, exists := regexCache.Load(pattern); exists {
		re = cachedRe.(*regexp.Regexp)
	} else {
		re = regexp.MustCompile(pattern)
		regexCache.Store(pattern, re)
	}

	matches := re.FindStringSubmatch(text)
	if len(matches) > 1 {
		return matches[1]
	}
	return "-"
}

func IntToString(v int) string {
	return strconv.Itoa(v)
}
