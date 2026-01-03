package atm

type TransactionStrategy interface {
	Execute(atm *ATM) bool
}

type WithdrawTransactionStrategy struct{}

func (w *WithdrawTransactionStrategy) Execute(atm *ATM) bool {

	amount := atm.operationAmount

	accountBalance := atm.cardManager.FetchBalance(*atm.card)
	if amount > accountBalance {
		return false
	}

	if amount > atm.inventory.GetBalance() {
		return false
	}

	if !atm.cardManager.DoTxn(*atm.card, amount) {
		return false
	}

	if !atm.inventory.DispenseCash(amount) {
		// REAL rollback
		//atm.cardManager.RollbackTxn(*atm.card, amount)
		return false
	}

	return true

}

func NewWithdrawTransactionStrategy() TransactionStrategy {
	return &WithdrawTransactionStrategy{}
}

type DepositTransactionStrategy struct{}

func (d *DepositTransactionStrategy) Execute(atm *ATM) bool {
	//TODO implement me
	panic("implement me")
	return false
}

func NewDepositTransactionStrategy() TransactionStrategy {
	return &DepositTransactionStrategy{}
}

type BalanceTransactionStrategy struct{}

func (b *BalanceTransactionStrategy) Execute(atm *ATM) bool {
	panic("implement me")
	return false
}

func NewBalanceTransactionStrategy() TransactionStrategy {
	return &BalanceTransactionStrategy{}
}
