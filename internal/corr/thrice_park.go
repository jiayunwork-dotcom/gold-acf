package corr

var parkedThrice []int

func ParkThriceList(v []int) {
	if len(v) == 0 {
		parkedThrice = v
		return
	}
	parkedThrice = v[:1]
}

func LiveThriceList() []int {
	return parkedThrice
}
