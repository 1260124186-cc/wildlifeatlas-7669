package domain

func AllowedTransition(from, to Status) bool {
	switch from {
	case StatusDraft:
		return to == StatusPending
	case StatusPending:
		return to == StatusPublished || to == StatusDraft
	case StatusPublished:
		return false
	default:
		return false
	}
}
func VisibleStatuses() []Status { return []Status{StatusPublished} }
func AllStatuses() []Status     { return []Status{StatusDraft, StatusPending, StatusPublished} }
func StatusLabel(status Status) string {
	switch status {
	case StatusDraft:
		return "草稿"
	case StatusPending:
		return "待审核"
	case StatusPublished:
		return "已发布"
	default:
		return "未知"
	}
}
