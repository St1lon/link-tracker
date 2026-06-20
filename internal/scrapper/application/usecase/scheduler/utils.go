package scheduler

func splitEvenly[T any](items []T, n int) [][]T {
	if n <= 0 {
		n = 1
	}
	if len(items) == 0 {
		return nil
	}
	if n > len(items) {
		n = len(items)
	}
	out := make([][]T, n)
	base, rem := len(items)/n, len(items)%n
	start := 0
	for i := range n {
		sz := base
		if i < rem {
			sz++
		}
		end := start + sz
		out[i] = items[start:end]
		start = end
	}
	return out
}
