package domain

// ContactRequestEmail contains the fields Orchestrator needs to deliver a prepared email.
type ContactRequestEmail struct {
	TargetEmail string
	Subject     string
	Body        string
}
