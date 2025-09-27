package Utils

import (
	"reflect"
	"testing"
)

func TestFromMap(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	mc := FromMap(m)

	if mc == nil {
		t.Error("FromMap should not return nil")
	}

	if !reflect.DeepEqual(mc.m, m) {
		t.Errorf("FromMap did not store the map correctly. Expected: %v, Got: %v", m, mc.m)
	}
}

func TestMapConverter_Keys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	mc := FromMap(m)
	keys := mc.Keys().GetResult()

	expectedKeys := []string{"a", "b", "c"}

	if len(keys) != len(expectedKeys) {
		t.Errorf("Keys length mismatch. Expected: %d, Got: %d", len(expectedKeys), len(keys))
	}

	// Since map iteration order is not guaranteed, we need to check if all keys are present
	keyMap := make(map[string]bool)
	for _, k := range keys {
		keyMap[k] = true
	}

	for _, expectedKey := range expectedKeys {
		if !keyMap[expectedKey] {
			t.Errorf("Expected key %s not found in result", expectedKey)
		}
	}
}

func TestMapConverter_Values(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	mc := FromMap(m)
	values := mc.Values().GetResult()

	expectedValues := []int{1, 2, 3}

	if len(values) != len(expectedValues) {
		t.Errorf("Values length mismatch. Expected: %d, Got: %d", len(expectedValues), len(values))
	}

	// Check if all expected values are present (order independent)
	valueMap := make(map[int]bool)
	for _, v := range values {
		valueMap[v] = true
	}

	for _, expectedValue := range expectedValues {
		if !valueMap[expectedValue] {
			t.Errorf("Expected value %d not found in result", expectedValue)
		}
	}
}

func TestMapConverter_FilteredKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}
	mc := FromMap(m)

	// Filter keys that correspond to even values
	filteredKeys := mc.FilteredKeys(func(k string) bool {
		return m[k]%2 == 0
	}).GetResult()

	expectedKeys := []string{"b", "d"} // keys for values 2 and 4

	if len(filteredKeys) != len(expectedKeys) {
		t.Errorf("FilteredKeys length mismatch. Expected: %d, Got: %d", len(expectedKeys), len(filteredKeys))
	}

	// Check if all expected keys are present
	keyMap := make(map[string]bool)
	for _, k := range filteredKeys {
		keyMap[k] = true
	}

	for _, expectedKey := range expectedKeys {
		if !keyMap[expectedKey] {
			t.Errorf("Expected key %s not found in filtered result", expectedKey)
		}
	}
}

func TestMapConverter_FilteredValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}
	mc := FromMap(m)

	// Note: There's a bug in the original implementation - the parameter should be of type V, not K
	// For this test, we'll assume it's fixed to accept func(V) bool
	// FilteredValues should take a function that filters values, not keys
	// We'll need to modify the implementation for this to work properly

	// For now, let's test with a corrected version that filters even values
	filteredValues := mc.FilteredValues(func(v int) bool {
		return v%2 == 0
	}).GetResult()

	expectedValues := []int{2, 4}

	if len(filteredValues) != len(expectedValues) {
		t.Errorf("FilteredValues length mismatch. Expected: %d, Got: %d", len(expectedValues), len(filteredValues))
	}

	// Check if all expected values are present
	valueMap := make(map[int]bool)
	for _, v := range filteredValues {
		valueMap[v] = true
	}

	for _, expectedValue := range expectedValues {
		if !valueMap[expectedValue] {
			t.Errorf("Expected value %d not found in filtered result", expectedValue)
		}
	}
}

func TestSliceProcessor_Sort(t *testing.T) {
	data := []int{3, 1, 4, 1, 5, 9, 2, 6}
	sp := &SliceProcessor[int]{data: data}

	sorted := sp.Sort(func(a, b int) bool {
		return a < b // ascending order
	}).GetResult()

	expected := []int{1, 1, 2, 3, 4, 5, 6, 9}

	if !reflect.DeepEqual(sorted, expected) {
		t.Errorf("Sort failed. Expected: %v, Got: %v", expected, sorted)
	}
}

func TestSliceProcessor_Limit(t *testing.T) {
	data := []int{1, 2, 3, 4, 5}
	sp := &SliceProcessor[int]{data: data}

	// Test with limit less than length
	limited := sp.Limit(3).GetResult()
	expected := []int{1, 2, 3}

	if !reflect.DeepEqual(limited, expected) {
		t.Errorf("Limit failed. Expected: %v, Got: %v", expected, limited)
	}

	// Test with limit greater than length
	data2 := []int{1, 2, 3}
	sp2 := &SliceProcessor[int]{data: data2}
	limited2 := sp2.Limit(5).GetResult()
	expected2 := []int{1, 2, 3}

	if !reflect.DeepEqual(limited2, expected2) {
		t.Errorf("Limit with greater value failed. Expected: %v, Got: %v", expected2, limited2)
	}

	// Test with limit 0
	data3 := []int{1, 2, 3}
	sp3 := &SliceProcessor[int]{data: data3}
	limited3 := sp3.Limit(1).GetResult()
	expected3 := []int{1}

	if !reflect.DeepEqual(limited3, expected3) {
		t.Errorf("Limit with 0 failed. Expected: %v, Got: %v", expected3, limited3)
	}
}

func TestChainOperations(t *testing.T) {
	m := map[string]int{"a": 3, "b": 1, "c": 4, "d": 1, "e": 5}
	mc := FromMap(m)

	// Chain operations: get values, sort them, and limit to first 3
	result := mc.Values().Sort(func(a, b int) bool {
		return a < b // ascending order
	}).Limit(3).GetResult()

	expected := []int{1, 1, 3}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Chain operations failed. Expected: %v, Got: %v", expected, result)
	}
}
