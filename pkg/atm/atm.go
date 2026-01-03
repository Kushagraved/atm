package atm

import (
	"atm/pkg/atm/services"
	"atm/pkg/models"
)

type ATM struct {
	id int64

	inventory *Inventory

	state        State
	stateFactory StateFactory

	cardManager services.CardManager
	card        *models.Card

	//account *models.AccountDetails

	operation           models.Operation
	transactionStrategy TransactionStrategy //OperationStrategy
	operationAmount     float64
}

func (a *ATM) UpdateState(state models.ATMState) {
	a.state = a.stateFactory.Create(state)
}

/*------------------------------------------------------------------------------*/

func (a *ATM) GetState() models.ATMState {
	return a.state.GetState()
}

func (a *ATM) InitiateTxn() {
	a.state.InitiateTxn(a)
}

func (a *ATM) ReadCardDetails(card models.Card, pin string) {
	a.state.ReadCardDetails(a, card, pin)
}

func (a *ATM) ReadOperationDetails(operation models.Operation) {
	a.state.ReadOperationDetails(a, operation)
}

func (a *ATM) PerformOperation(amount float64) {
	a.state.PerformOperation(a, amount)
}

func (a *ATM) CancelTxn() {
	a.state.CancelTxn(a)
}

func NewATM(id int64, cardManager services.CardManager) *ATM {
	return &ATM{
		id:           id,
		inventory:    NewInventory(),
		state:        NewIdleState(),
		stateFactory: NewStateFactory(),
		cardManager:  cardManager,
	}
}
