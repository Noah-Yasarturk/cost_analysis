package http

import (
	"cost_analysis/internal/domain"
)

const YYYY_MM_DD_FMT = "2006-01-02"

type ErrorMessage struct {
	Message string `json:"message"`
}

type TransactionResponse struct {
	// TODO define / map
	TransactionDate       string `json:"transactionDate"`
	MerchantNameOrTxnDesc string `json:"merchantOrDesc"`
}

type CreditCardStatementResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
}

func toHttp(stmt *domain.CreditCardStatement) *CreditCardStatementResponse {
	txns := []TransactionResponse{}
	for _, t := range stmt.Transactions {
		txns = append(txns, TransactionResponse{
			TransactionDate:       t.TransactionDate.Format(YYYY_MM_DD_FMT),
			MerchantNameOrTxnDesc: t.MerchantNameOrTxnDesc,
		})
	}
	return &CreditCardStatementResponse{
		Transactions: txns,
	}
}
