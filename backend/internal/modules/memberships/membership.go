package memberships

type Membership struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspaceId"`
	UserID      string `json:"userId"`
	RoleID      string `json:"roleId"`
	Status      string `json:"status"`
}
