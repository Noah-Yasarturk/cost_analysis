package domain

import "time"

type Transaction struct {
	TransactionDate       time.Time
	MerchantNameOrTxnDesc string
}
