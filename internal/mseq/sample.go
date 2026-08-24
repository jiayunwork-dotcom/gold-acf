package mseq

import "fmt"

// Prefix 返回序列前 n 位（n 超过长度时按周期循环补足）。
func (s *Sequence) Prefix(n int) (*Sequence, error) {
	if n <= 0 {
		return nil, fmt.Errorf("前缀长度必须为正: %d", n)
	}
	if n <= s.N {
		return &Sequence{N: n, Chips: append([]int8(nil), s.Chips[:n]...)}, nil
	}
	chips := make([]int8, n)
	for i := 0; i < n; i++ {
		chips[i] = s.At(i)
	}
	return &Sequence{N: n, Chips: chips}, nil
}

// Window 返回从 from 开始的 length 位（循环下标）。
func (s *Sequence) Window(from, length int) (*Sequence, error) {
	if length <= 0 {
		return nil, fmt.Errorf("窗口长度必须为正: %d", length)
	}
	chips := make([]int8, length)
	for i := 0; i < length; i++ {
		chips[i] = s.At(from + i)
	}
	return &Sequence{N: length, Chips: chips}, nil
}

// Runs 统计序列中连续同号游程的长度分布，按游程长度分组。
// 返回 map[游程长度]出现次数。
func (s *Sequence) Runs() map[int]int {
	dist := make(map[int]int)
	if s.N == 0 {
		return dist
	}
	run := 1
	for i := 1; i <= s.N; i++ {
		if i < s.N && s.Chips[i] == s.Chips[i-1] {
			run++
			continue
		}
		dist[run]++
		run = 1
	}
	return dist
}

// TransitionCount 返回序列中相邻位发生翻转的位置数（环形统计）。
func (s *Sequence) TransitionCount() int {
	cnt := 0
	for i := 0; i < s.N; i++ {
		if s.At(i) != s.At(i+1) {
			cnt++
		}
	}
	return cnt
}

// Segment 返回第 seg 段（每段 length 位），用于大周期序列的分片输出。
func (s *Sequence) Segment(seg, length int) (*Sequence, error) {
	from := seg * length
	if from < 0 || from >= s.N {
		return nil, fmt.Errorf("段号越界: %d (序列长度 %d)", seg, s.N)
	}
	return s.Window(from, length)
}
