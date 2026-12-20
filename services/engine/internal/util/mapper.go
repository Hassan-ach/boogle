package util

import "github.com/google/uuid"

type Mapper[k comparable] interface {
	MapValue(id k)
	GetIndex(id k) (int, bool)
	GetValues() []k
	GetSize() int
	GetValueByIndex(idx int) (k, bool)
}

type mapper[T comparable] struct {
	index   map[T]int
	reverse []T
	nextIdx int
}

func newMapper[T comparable](capacity int) *mapper[T] {
	return &mapper[T]{index: make(map[T]int), reverse: make([]T, 0, capacity)}
}

func (m *mapper[T]) MapValue(id T) {
	if _, exists := m.index[id]; !exists {
		m.index[id] = m.nextIdx
		m.reverse = append(m.reverse, id)
		m.nextIdx++
	}
}

func (m mapper[T]) GetIndex(id T) (int, bool) {
	idx, ok := m.index[id]
	return idx, ok
}

func (m mapper[T]) GetValues() []T {
	dst := make([]T, len(m.reverse))
	copy(dst, m.reverse)
	return dst
}

func (m mapper[T]) GetSize() int {
	return m.nextIdx
}

func (m mapper[T]) GetValueByIndex(idx int) (T, bool) {
	var zero T
	if idx < 0 || idx >= len(m.reverse) {
		return zero, false
	}
	return m.reverse[idx], true
}

type PageMapper = mapper[uuid.UUID]

type WordMapper = mapper[string]

func NewPageMapper() *PageMapper {
	return newMapper[uuid.UUID](1024)
}

func NewWordMapper() *WordMapper {
	return newMapper[string](8)
}
