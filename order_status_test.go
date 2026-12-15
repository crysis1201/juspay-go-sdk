package juspay

import "testing"

func TestOrderStatusResponsePrimaryTxn(t *testing.T) {
	topCard, txnCard := &Card{CardReference: "top"}, &Card{CardReference: "txn"}
	txnList := []OrderStatusTxn{{Card: txnCard, PaymentMethodType: "CARD", TxnID: "t1", Refunds: []OrderRefund{{ID: "r1"}}}}

	card, pmt, txnID, refunds := (&OrderStatusResponse{Card: topCard, PaymentMethodType: "UPI", TxnID: "t0", TxnList: txnList}).PrimaryTxn()
	if card != topCard || pmt != "UPI" || txnID != "t0" || len(refunds) != 1 {
		t.Errorf("top-level fields not preferred: %v %q %q %v", card, pmt, txnID, refunds)
	}
	card, pmt, txnID, refunds = (&OrderStatusResponse{TxnList: txnList}).PrimaryTxn()
	if card != txnCard || pmt != "CARD" || txnID != "t1" || len(refunds) != 1 || refunds[0].ID != "r1" {
		t.Errorf("txn_list[0] not used: %v %q %q %v", card, pmt, txnID, refunds)
	}
	if card, _, txnID, _ := (&OrderStatusResponse{}).PrimaryTxn(); card != nil || txnID != "" {
		t.Errorf("empty order: %v %q", card, txnID)
	}
}
