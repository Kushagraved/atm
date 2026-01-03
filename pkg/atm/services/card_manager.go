package services

import (
	"atm/pkg/models"
)

type CardManager interface {
	ValidateCard(card models.Card, pin string) bool
	FetchBalance(card models.Card) float64
	DoTxn(card models.Card, amount float64) bool
}

type CardManagerImpl struct{}

func (c *CardManagerImpl) DoTxn(card models.Card, amount float64) bool {
	return true
}

func (c *CardManagerImpl) ValidateCard(card models.Card, pin string) bool {
	return true
}

func (c *CardManagerImpl) FetchBalance(card models.Card) float64 {
	return 1_00_000
}

func NewCardManager() CardManager {
	return &CardManagerImpl{}
}
