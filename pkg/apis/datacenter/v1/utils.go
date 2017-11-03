package v1


func (s *Datacenter) RemoveCondition(scondtype DatacenterConditionType) {
	copyCond := make([]DatacenterCondition, 0)
  if s.Status.Conditions == nil {
    s.Status.Conditions = copyCond
  }
	for _, c := range s.Status.Conditions {
   if c.ConditionType != scondtype {
     copyCond = append(copyCond, c)
	 }
	}
	s.Status.Conditions = copyCond
}
