package domain

type ValidationIssue struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
type ValidationReport struct {
	Valid  bool              `json:"valid"`
	Issues []ValidationIssue `json:"issues,omitempty"`
}

func NewValidationReport() ValidationReport {
	return ValidationReport{Valid: true, Issues: []ValidationIssue{}}
}
func (r *ValidationReport) Add(field, message string) {
	r.Valid = false
	r.Issues = append(r.Issues, ValidationIssue{Field: field, Message: message})
}
func (r ValidationReport) Count() int { return len(r.Issues) }
func (r ValidationReport) First() ValidationIssue {
	if len(r.Issues) == 0 {
		return ValidationIssue{}
	}
	return r.Issues[0]
}
func (r ValidationReport) Fields() []string {
	fields := make([]string, 0, len(r.Issues))
	for _, issue := range r.Issues {
		fields = append(fields, issue.Field)
	}
	return UniqueStrings(fields)
}
