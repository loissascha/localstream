package pages

// Pages with no transient resources retain their state for the whole visit.
type lifecycle struct{}

func (lifecycle) OnEnter() {}
func (lifecycle) OnLeave() {}
