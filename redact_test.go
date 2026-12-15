package juspay

import "testing"

func TestCreateTransactionRequestRedacted(t *testing.T) {
	req := CreateTransactionRequest{CardToken: "tok", OrderID: "o1"}
	got := req.Redacted()
	if got.CardToken != redacted || got.OrderID != "o1" || req.CardToken != "tok" {
		t.Errorf("Redacted() = %+v, original %+v", got, req)
	}
}

func TestOrderStatusResponseRedacted(t *testing.T) {
	resp := OrderStatusResponse{
		Card:    &Card{CardToken: "tok1", LastFourDigits: "1111"},
		TxnList: []OrderStatusTxn{{Card: &Card{CardToken: "tok2"}}, {}},
	}
	got := resp.Redacted()
	if got.Card.CardToken != redacted || got.Card.LastFourDigits != "1111" || got.TxnList[0].Card.CardToken != redacted || got.TxnList[1].Card != nil {
		t.Errorf("Redacted() = %+v", got)
	}
	if resp.Card.CardToken != "tok1" || resp.TxnList[0].Card.CardToken != "tok2" {
		t.Error("Redacted() changed the original")
	}
}
