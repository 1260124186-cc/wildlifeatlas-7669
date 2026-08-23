package domain

import "strings"

func StatusLabels() map[Status]string {
	return map[Status]string{StatusDraft: "草稿", StatusPending: "待审核", StatusPublished: "已发布"}
}
func DecisionLabels() map[Decision]string {
	return map[Decision]string{DecisionApprove: "批准", DecisionReturn: "退回"}
}
func NormalizeStatus(value string) Status { return Status(strings.TrimSpace(strings.ToLower(value))) }
func NormalizeDecision(value string) Decision {
	return Decision(strings.TrimSpace(strings.ToLower(value)))
}
func IsTerminal(status Status) bool   { return status == StatusPublished }
func IsEditable(status Status) bool   { return status == StatusDraft }
func IsReviewable(status Status) bool { return status == StatusPending }
