//go:build !unix && !windows

package daifuku

func (s *Screen) startSignals() {}
