# Permissions

Authorization is designed as authentication + RBAC + workspace scope. A request must identify a user, the user must hold the required action permission, and the resource must belong to a workspace where the user has an active membership.

Permission names use `resource.action`, for example `member.invite` and `workspace.update`.
