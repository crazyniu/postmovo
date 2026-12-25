package deliveryfailure

// ReconnectKinds are the failures stored on a channel that only reconnecting
// it ends. The regular check of accounts writes "authentication".
var ReconnectKinds = []string{KindAuthExpired, KindReconnectRequired, KindPermission, "authentication"}

// NotReconnected is the failure of a planned post whose channel nobody
// reconnected in time.
func NotReconnected() Failure {
	return failureForKind(KindReconnectRequired, "not_reconnected", 0, 0)
}
