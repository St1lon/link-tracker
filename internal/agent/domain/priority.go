package domain

import "strings"

type Priority string

const (
	PriorityHigh   Priority = "HIGH"
	PriorityMedium Priority = "MEDIUM"
	PriorityLow    Priority = "LOW"
)

const (
	priorityRankLow = iota + 1
	priorityRankMedium
	priorityRankHigh
)

type PrioritizationConfig struct {
	HighKeywords []string
	LowKeywords  []string
}

type Prioritizer interface {
	Prioritize(text string) Priority
}

type KeywordPrioritizer struct {
	cfg PrioritizationConfig
}

func NewKeywordPrioritizer(cfg PrioritizationConfig) KeywordPrioritizer {
	return KeywordPrioritizer{cfg: cfg}
}

func (p KeywordPrioritizer) Prioritize(text string) Priority {
	return Prioritize(text, p.cfg)
}

func Prioritize(text string, cfg PrioritizationConfig) Priority {
	lowerText := strings.ToLower(text)
	if containsAnyKeyword(lowerText, cfg.HighKeywords) {
		return PriorityHigh
	}
	if containsAnyKeyword(lowerText, cfg.LowKeywords) {
		return PriorityLow
	}
	return PriorityMedium
}

func MaxPriority(current, next Priority) Priority {
	if priorityRank(next) > priorityRank(current) {
		return next
	}
	return current
}

func containsAnyKeyword(lowerText string, keywords []string) bool {
	for _, keyword := range keywords {
		keyword = strings.ToLower(strings.TrimSpace(keyword))
		if keyword != "" && strings.Contains(lowerText, keyword) {
			return true
		}
	}
	return false
}

func priorityRank(priority Priority) int {
	switch priority {
	case PriorityHigh:
		return priorityRankHigh
	case PriorityMedium:
		return priorityRankMedium
	case PriorityLow:
		return priorityRankLow
	default:
		return 0
	}
}
