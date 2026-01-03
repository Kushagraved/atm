package atm

import (
	"atm/pkg/models"
	"fmt"
)

type Inventory struct {
	denomination map[models.CashDenomination]int64
}

func NewInventory() *Inventory {
	return &Inventory{
		denomination: map[models.CashDenomination]int64{
			models.CashDenomination200: 10,
		},
	}
}

func (i *Inventory) GetBalance() float64 {
	var total int64
	for denom, count := range i.denomination {
		total += int64(denom) * count
	}
	return float64(total)
}

func (i *Inventory) DispenseCash(amount float64) bool {
	fmt.Println("DispenseCash", amount)
	return true
}
