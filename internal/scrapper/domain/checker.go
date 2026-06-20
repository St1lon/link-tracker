package domain

import "context"

type Checker interface {
	RunCheckCycle(ctx context.Context) error
}
