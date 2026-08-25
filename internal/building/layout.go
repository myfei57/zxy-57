package building

func Distance(from, to int) int {
	if from > to {
		return from - to
	}
	return to - from
}

func Direction(from, to int) string {
	if from < to {
		return "up"
	}
	if from > to {
		return "down"
	}
	return "none"
}

func Between(floor, lo, hi int) bool {
	if lo > hi {
		lo, hi = hi, lo
	}
	return floor >= lo && floor <= hi
}
