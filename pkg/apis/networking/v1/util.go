// Copyright (c) 2018 Rio Advancement Inc.

package v1

func (n *Network) IsConditionTrue(ctype NetworkConditionType) bool {
	if n.Status.Conditions == nil {
		n.Status.Conditions = make([]NetworkCondition, 0)
	}
	for _, cond := range n.Status.Conditions {
		if cond.Type == ctype && cond.Status == ConditionTrue {
			return true
		}
	}
	return false
}
