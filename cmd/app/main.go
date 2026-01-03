package main

import (
	"atm/pkg/atm"
	"atm/pkg/atm/services"
	"atm/pkg/models"
	"fmt"
)

func main() {

	atmObj := atm.NewATM(1, services.NewCardManager())

	fmt.Println(atmObj.GetState())
	atmObj.InitiateTxn()
	fmt.Println(atmObj.GetState())
	atmObj.ReadCardDetails(models.Card{}, "1234")
	fmt.Println(atmObj.GetState())
	atmObj.ReadOperationDetails(models.OperationWithdraw)
	fmt.Println(atmObj.GetState())
	atmObj.PerformOperation(100)

}
