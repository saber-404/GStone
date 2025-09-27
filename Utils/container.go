package Utils

import "sort"

// MapConverter 链式转换器
type MapConverter[K comparable, V any] struct {
	m map[K]V
}

func FromMap[K comparable, V any](m map[K]V) *MapConverter[K, V] {
	return &MapConverter[K, V]{m: m}
}

// Keys 获取键
func (mc *MapConverter[K, V]) Keys() *SliceProcessor[K] {
	keys := make([]K, 0, len(mc.m))
	for k := range mc.m {
		keys = append(keys, k)
	}
	return &SliceProcessor[K]{data: keys}
}

// Values 获取值
func (mc *MapConverter[K, V]) Values() *SliceProcessor[V] {
	values := make([]V, 0, len(mc.m))
	for _, v := range mc.m {
		values = append(values, v)
	}
	return &SliceProcessor[V]{data: values}
}

// FilteredKeys 被过滤后的Keys
func (mc *MapConverter[K, V]) FilteredKeys(selected func(K) bool) *SliceProcessor[K] {
	keys := make([]K, 0, len(mc.m))
	for k := range mc.m {
		if selected(k) {
			keys = append(keys, k)
		}
	}
	return &SliceProcessor[K]{data: keys}
}

// FilteredValues 被过滤后的Values
func (mc *MapConverter[K, V]) FilteredValues(selected func(V) bool) *SliceProcessor[V] {
	values := make([]V, 0, len(mc.m))
	for _, v := range mc.m {
		if selected(v) {
			values = append(values, v)
		}
	}
	return &SliceProcessor[V]{data: values}
}

// SliceProcessor 切片处理器
type SliceProcessor[T any] struct {
	data []T
}

// Sort 排序
func (sp *SliceProcessor[T]) Sort(sortFunc func(a, b T) bool) *SliceProcessor[T] {
	sort.Slice(sp.data, func(i, j int) bool {
		return sortFunc(sp.data[i], sp.data[j])
	})
	return sp
}

// Limit 限制长度
func (sp *SliceProcessor[T]) Limit(limit int) *SliceProcessor[T] {
	if limit > 0 && limit < len(sp.data) {
		sp.data = sp.data[:limit]
	}
	return sp
}

// GetResult 获取结果
func (sp *SliceProcessor[T]) GetResult() []T {
	return sp.data
}
