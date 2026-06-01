package validator

import (
    "errors"
    "strings"
)

const MaxSourceSize = 256 * 1024 // 256 KB

var allowed = map[string]bool{
    "py3": true,
    "cpp": true,
}

func ValidateRun(language, source string) error {
    if !allowed[language] {
        return errors.New("language not allowed")
    }
    if len(strings.TrimSpace(source)) == 0 {
        return errors.New("empty source")
    }
    if len(source) > MaxSourceSize {
        return errors.New("source too large")
    }
    if strings.Contains(source, "..") || strings.ContainsAny(source, "\\/") {
        return errors.New("invalid characters in source")
    }
    return nil
}
