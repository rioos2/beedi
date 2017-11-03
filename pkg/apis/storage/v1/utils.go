package v1


func (s *Status) RemoveOldCondition(scondtype StorageConditionType) {
	copyCond := make([]Condition, 0)
  if s.Conditions == nil {
    s.Conditions = copyCond
  }
	for _, c := range s.Conditions {
   if c.ConditionType != scondtype {
     copyCond = append(copyCond, c)
	 }
	}
	s.Conditions = copyCond
}
