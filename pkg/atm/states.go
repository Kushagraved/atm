package atm

import (
	"atm/pkg/models"
)

type State interface {
	GetState() models.ATMState

	//TODO: Pass atm as function paramter or embbed in class?
	InitiateTxn(atm *ATM)
	ReadCardDetails(atm *ATM, card models.Card, pin string)
	ReadOperationDetails(atm *ATM, operation models.Operation)
	PerformOperation(atm *ATM, amount float64)
	CancelTxn(atm *ATM)
}

/*-----------------------------------------------------------------------------------*/

type IdleState struct{}

func (i *IdleState) PerformOperation(atm *ATM, amount float64) {
	//TODO implement me
	panic("implement me")
}

func NewIdleState() State {
	return &IdleState{}
}

func (i *IdleState) GetState() models.ATMState {
	return models.AtmStateIdle
}

func (i *IdleState) InitiateTxn(atm *ATM) {
	//txnID := time.Now().UnixNano()
	atm.UpdateState(models.AtmStateReadCardDetails)
	return
}

func (i *IdleState) ReadCardDetails(atm *ATM, card models.Card, pin string) {
	//TODO implement me
	panic("implement me")
}

func (i *IdleState) ReadOperationDetails(atm *ATM, operation models.Operation) {
	//TODO implement me
	panic("implement me")
}

func (i *IdleState) DepositCash(atm *ATM, txnID int64) {
	//TODO implement me
	panic("implement me")
}

func (i *IdleState) CancelTxn(atm *ATM) {
	//TODO implement me
	panic("implement me")
}

/*---------------------------------------------------------------------------------------*/

type ReadCardDetails struct{}

func (r *ReadCardDetails) PerformOperation(atm *ATM, amount float64) {
	//TODO implement me
	panic("implement me")
}

func NewReadCardDetails() State {
	return &ReadCardDetails{}
}

func (r *ReadCardDetails) GetState() models.ATMState {
	return models.AtmStateReadCardDetails
}

func (r *ReadCardDetails) InitiateTxn(atm *ATM) {
	panic("implement me")

}

func (r *ReadCardDetails) ReadCardDetails(atm *ATM, card models.Card, pin string) {
	//Validate card
	isValid := atm.cardManager.ValidateCard(card, pin)
	if !isValid {
		atm.UpdateState(models.AtmStateEjectCard)
		return
	}

	atm.card = &card
	atm.UpdateState(models.AtmStateReadOperationDetails)
}

func (r *ReadCardDetails) ReadOperationDetails(atm *ATM, operation models.Operation) {
	//TODO implement me
	panic("implement me")
}

func (r *ReadCardDetails) CancelTxn(atm *ATM) {
	//TODO implement me
	panic("implement me")
}

/*-------------------------------------------------------------------------------------*/

type ReadOperationDetails struct{}

func (r *ReadOperationDetails) PerformOperation(atm *ATM, amount float64) {
	//TODO implement me
	panic("implement me")
}

func NewReadOperationDetails() State {
	return &ReadOperationDetails{}
}

func (r *ReadOperationDetails) GetState() models.ATMState {
	return models.AtmStateReadOperationDetails
}

func (r *ReadOperationDetails) InitiateTxn(atm *ATM) {
	//TODO implement me
	panic("implement me")
}

func (r *ReadOperationDetails) ReadCardDetails(atm *ATM, card models.Card, pin string) {
	//TODO implement me
	panic("implement me")
}

func (r *ReadOperationDetails) ReadOperationDetails(atm *ATM, operation models.Operation) {
	var transactionStrategy TransactionStrategy
	switch operation {
	case models.OperationDeposit:
		transactionStrategy = NewDepositTransactionStrategy()
	case models.OperationWithdraw:
		transactionStrategy = NewWithdrawTransactionStrategy()
	case models.OperationBalanceEnquiry:
		transactionStrategy = NewBalanceTransactionStrategy()
	}
	atm.operation = operation
	atm.transactionStrategy = transactionStrategy
	atm.UpdateState(models.AtmStatePerformOperation)
}

func (r *ReadOperationDetails) CancelTxn(atm *ATM) {
	//TODO implement me
	panic("implement me")
}

/*-------------------------------------------------------------------------------------*/

type PerformOperationDetails struct{}

func NewPerformOperationDetails() State {
	return &PerformOperationDetails{}
}

func (p *PerformOperationDetails) GetState() models.ATMState {
	return models.AtmStatePerformOperation
}

func (p *PerformOperationDetails) InitiateTxn(atm *ATM) {
	//TODO implement me
	panic("implement me")
}

func (p *PerformOperationDetails) ReadCardDetails(atm *ATM, card models.Card, pin string) {
	//TODO implement me
	panic("implement me")
}

func (p *PerformOperationDetails) ReadOperationDetails(atm *ATM, operation models.Operation) {
	//TODO implement me
	panic("implement me")
}

func (p *PerformOperationDetails) PerformOperation(atm *ATM, amount float64) {
	atm.operationAmount = amount
	isSuccessful := atm.transactionStrategy.Execute(atm)
	if isSuccessful {
		atm.UpdateState(models.AtmStatePerformOperation)
	} else {
		atm.UpdateState(models.AtmStateReadOperationDetails)
	}
}

func (p *PerformOperationDetails) CancelTxn(atm *ATM) {
	//TODO implement me
	panic("implement me")
}

/*-------------------------------------------------------------------------------------*/

type EjectCard struct{}

func (e *EjectCard) GetState() models.ATMState {
	return models.AtmStateEjectCard
}

func (e *EjectCard) InitiateTxn(atm *ATM) {
	//TODO implement me
	panic("implement me")
}

func (e *EjectCard) ReadCardDetails(atm *ATM, card models.Card, pin string) {
	//TODO implement me
	panic("implement me")
}

func (e *EjectCard) ReadOperationDetails(atm *ATM, operation models.Operation) {
	//TODO implement me
	panic("implement me")
}

func (e *EjectCard) PerformOperation(atm *ATM, amount float64) {
	//TODO implement me
	panic("implement me")
}

func (e *EjectCard) CancelTxn(atm *ATM) {
	//TODO implement me
	panic("implement me")
}

func NewEjectCardDetails() State {
	return &EjectCard{}
}
