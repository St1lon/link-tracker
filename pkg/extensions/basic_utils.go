package extensions

import (
	"context"
	"strings"
)

func CloneStrings(source []string) []string {
	if len(source) == 0 {
		return nil
	}
	result := make([]string, len(source))
	copy(result, source)
	return result
}

func Unique(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func IsDuplicateKeyError(err error) bool {
	return err != nil && len(err.Error()) > 0 &&
		(ContainsStr(err.Error(), "23505") || ContainsStr(err.Error(), "duplicate key"))
}

func ContainsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && StringContains(s, sub))
}

func StringContains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

type memoryTxKey struct{}

func CtxWithMemoryTx(ctx context.Context) context.Context {
	return context.WithValue(ctx, memoryTxKey{}, struct{}{})
}

func InMemoryTx(ctx context.Context) bool {
	_, ok := ctx.Value(memoryTxKey{}).(struct{})
	return ok
}

func TruncateText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if s == "" || maxLen <= 0 {
		return ""
	}

	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}

	const ellipsisLen = 3
	if maxLen <= ellipsisLen {
		return string(r[:maxLen])
	}

	return string(r[:maxLen-ellipsisLen]) + "..."
}
