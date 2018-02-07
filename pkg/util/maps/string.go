// Copyright (c) 2018 Rio Advancement Inc.

package maps

// CopySS makes a shallow copy of a map.
func CopySS(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	copy := make(map[string]string, len(m))
	for k, v := range m {
		copy[k] = v
	}
	return copy
}

func ContainsValue(m map[string]string, val string) bool {
	for _, v := range m {
		if v == val {
			return true
		}
	}
	return false
}

func ContainsKey(m map[string]string, key string) bool {
	_, found := m[key]
	return found
}
