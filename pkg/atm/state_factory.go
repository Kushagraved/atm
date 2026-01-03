package atm

import "atm/pkg/models"

type StateFactory interface {
	Create(stateType models.ATMState) State
}

type DefaultStateFactory struct{}

func NewStateFactory() StateFactory {
	return &DefaultStateFactory{}
}

func (f *DefaultStateFactory) Create(stateType models.ATMState) State {
	switch stateType {
	case models.AtmStateIdle:
		return NewIdleState()
	case models.AtmStateReadCardDetails:
		return NewReadCardDetails()
	case models.AtmStateReadOperationDetails:
		return NewReadOperationDetails()
	case models.AtmStatePerformOperation:
		return NewPerformOperationDetails()
	case models.AtmStateEjectCard:
		return NewEjectCardDetails()

	default:
		panic("unknown state")
	}
}
