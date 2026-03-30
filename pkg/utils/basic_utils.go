package utils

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