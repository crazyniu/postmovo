package trackedlinks

// Config defines the operator-controlled short host and branded CNAME target.
// An empty value disables the corresponding type of issuance.
type Config struct {
	StopSharedIssuance bool
	SharedHost         string
	CNAME              string
}

