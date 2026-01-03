package models

type Operation int

const (
	OperationDeposit Operation = iota
	OperationWithdraw
	OperationBalanceEnquiry
)

type ATMState int

const (
	AtmStateIdle ATMState = iota
	AtmStateReadCardDetails
	AtmStateReadOperationDetails
	AtmStatePerformOperation
	AtmStateEjectCard
)

type Card struct {
}

type AccountDetails struct {
	Balance float64
}

type CashDenomination int

const (
	CashDenomination10  CashDenomination = 10
	CashDenomination20  CashDenomination = 20
	CashDenomination100 CashDenomination = 100
	CashDenomination200 CashDenomination = 200
)
