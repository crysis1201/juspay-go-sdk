package juspay

// Order and transaction status ids (the status_id field).
const (
	StatusIDNew                  = 10
	StatusIDStarted              = 20
	StatusIDCharged              = 21
	StatusIDJuspayDeclined       = 22
	StatusIDPendingVBV           = 23
	StatusIDVBVSuccessful        = 24
	StatusIDAuthorized           = 25
	StatusIDAuthenticationFailed = 26
	StatusIDAuthorizationFailed  = 27
	StatusIDAuthorizing          = 28
	StatusIDVoided               = 31
	StatusIDVoidInitiated        = 32
	StatusIDCaptureInitiated     = 33
	StatusIDCaptureFailed        = 34
	StatusIDVoidFailed           = 35
	StatusIDAutoRefunded         = 36
	StatusIDPartialCharged       = 37
	StatusIDNotFound             = 40
)

var statusIDs = map[string]int{
	"NEW":                   StatusIDNew,
	"STARTED":               StatusIDStarted,
	"CHARGED":               StatusIDCharged,
	"JUSPAY_DECLINED":       StatusIDJuspayDeclined,
	"PENDING_VBV":           StatusIDPendingVBV,
	"VBV_SUCCESSFUL":        StatusIDVBVSuccessful,
	"AUTHORIZED":            StatusIDAuthorized,
	"AUTHENTICATION_FAILED": StatusIDAuthenticationFailed,
	"AUTHORIZATION_FAILED":  StatusIDAuthorizationFailed,
	"AUTHORIZING":           StatusIDAuthorizing,
	"VOIDED":                StatusIDVoided,
	"VOID_INITIATED":        StatusIDVoidInitiated,
	"CAPTURE_INITIATED":     StatusIDCaptureInitiated,
	"CAPTURE_FAILED":        StatusIDCaptureFailed,
	"VOID_FAILED":           StatusIDVoidFailed,
	"AUTO_REFUNDED":         StatusIDAutoRefunded,
	"PARTIAL_CHARGED":       StatusIDPartialCharged,
	"NOT_FOUND":             StatusIDNotFound,
}

// StatusIDFor returns the status_id for a status name, and false if the name is unknown.
func StatusIDFor(status string) (int, bool) {
	id, ok := statusIDs[status]
	return id, ok
}

// StatusID returns the status_id of the transaction's status, which POST /txns returns only as a name.
func (r *TransactionResponse) StatusID() (int, bool) {
	return StatusIDFor(r.Status)
}
