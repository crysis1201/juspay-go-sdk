package juspay

// PrimaryTxn returns the transaction fields of an order status: from the top level, as for a CHARGED order, and
// otherwise from txn_list[0], as for a PARTIAL_CHARGED one (the order is assumed to have a single transaction).
func (r *OrderStatusResponse) PrimaryTxn() (card *Card, paymentMethodType, txnID string, refunds []OrderRefund) {
	card = r.Card
	paymentMethodType = r.PaymentMethodType
	txnID = r.TxnID
	refunds = r.Refunds

	if len(r.TxnList) == 0 {
		return
	}
	primary := r.TxnList[0]
	if card == nil {
		card = primary.Card
	}
	if paymentMethodType == "" {
		paymentMethodType = primary.PaymentMethodType
	}
	if txnID == "" {
		txnID = primary.TxnID
	}
	if len(refunds) == 0 {
		refunds = primary.Refunds
	}
	return
}
