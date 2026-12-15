package juspay

const redacted = "[REDACTED]"

// Redacted returns a copy without the card token, which can charge the saved card, for logging.
func (r CreateTransactionRequest) Redacted() CreateTransactionRequest {
	if r.CardToken != "" {
		r.CardToken = redacted
	}
	return r
}

// Redacted returns a copy without card tokens, for logging. The original is not changed.
func (r OrderStatusResponse) Redacted() OrderStatusResponse {
	r.Card = redactCard(r.Card)
	r.TxnList = append([]OrderStatusTxn(nil), r.TxnList...)
	for i := range r.TxnList {
		r.TxnList[i].Card = redactCard(r.TxnList[i].Card)
	}
	return r
}

func redactCard(c *Card) *Card {
	if c == nil || c.CardToken == "" {
		return c
	}
	card := *c
	card.CardToken = redacted
	return &card
}
