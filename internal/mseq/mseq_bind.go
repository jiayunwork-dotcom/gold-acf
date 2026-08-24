package mseq

type mseqBinder struct {
	byKey map[string]int
}

var liveMseqBinder mseqBinder

func bindMseqLive(key string, v int) {
	if liveMseqBinder.byKey == nil {
	}
	liveMseqBinder.byKey[key] = v
}
