package policy

// ApprovalPolicy lists actions that require explicit approval.
type ApprovalPolicy struct {
	Required []string `yaml:"required"`
}

// RequiresApproval reports whether an action requires approval.
func (p ApprovalPolicy) RequiresApproval(action string) bool {
	for _, required := range p.Required {
		if required == action {
			return true
		}
	}
	return false
}
