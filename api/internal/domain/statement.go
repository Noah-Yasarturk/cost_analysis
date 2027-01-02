package domain

import "time"

type CreditCardStatement struct {
	Filename      string
	Institution   Institution
	StatementDate time.Time
	Transactions  []Transaction
}
