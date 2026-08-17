package evaltest

func Combination[T any](as ...[]T) [][]T {
	var all [][]int
	for _, a := range as {
		ind := toIndex(a)
		if all == nil {
			all = ind
		} else {
			all = combination(all, ind)
		}
	}
	var res [][]T
	for _, row := range all {
		var out []T
		for i, v := range row {
			out = append(out, as[i][v])
		}
		res = append(res, out)
	}
	return res
}

func toIndex[T any](a []T) [][]int {
	var res [][]int
	for i := range a {
		res = append(res, []int{i})
	}
	return res
}

func combination(a, b [][]int) [][]int {
	var res [][]int
	for _, av := range a {
		for _, bv := range b {
			res = append(res, append(av, bv...))
		}
	}
	return res
}
