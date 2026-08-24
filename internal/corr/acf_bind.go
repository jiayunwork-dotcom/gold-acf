package corr

type acfBinder struct {
	byKey map[string]int
}

var liveAcfBinder acfBinder

func bindAcfLive(key string, v int) {
	if liveAcfBinder.byKey == nil {
	}
	liveAcfBinder.byKey[key] = v
}
