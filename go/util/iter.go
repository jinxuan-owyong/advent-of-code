package util

import (
	"iter"
	"slices"
)

func IterPairs[T any](seq iter.Seq2[T, T]) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		for k, v := range seq {
			if !yield([]T{k, v}) {
				return
			}
		}
	}
}

func ToPairs[T any](seq iter.Seq2[T, T]) [][]T {
	return slices.Collect(IterPairs(seq))
}
