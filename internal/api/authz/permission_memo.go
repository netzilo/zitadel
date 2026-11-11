package authz

import (
	"context"
	"sync"
)

type permissionMemoEntry struct {
	userID     string
	permission string
	orgID      string
}

// permissionMemo keeps the permissions which were already resolved for the authenticated user,
// so that checking many resources of the same organisation does not search the memberships once per resource.
type permissionMemo struct {
	mu          sync.Mutex
	permissions map[permissionMemoEntry][]string
}

// WithPermissionMemo returns a context in which [CheckPermission] resolves the requested permissions
// of the authenticated user only once per user, permission and organisation.
// The permission on the specific resource is still checked on every call.
//
// The returned context must only be used for checks of the same user with the same resolver and role mappings,
// e.g. while filtering the result of a single list request.
func WithPermissionMemo(ctx context.Context) context.Context {
	return context.WithValue(ctx, permissionMemoKey, &permissionMemo{
		permissions: make(map[permissionMemoEntry][]string),
	})
}

func permissionMemoFromCtx(ctx context.Context) *permissionMemo {
	memo, _ := ctx.Value(permissionMemoKey).(*permissionMemo)
	return memo
}

func (m *permissionMemo) get(userID, permission, orgID string) ([]string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	permissions, ok := m.permissions[permissionMemoEntry{userID: userID, permission: permission, orgID: orgID}]
	return permissions, ok
}

func (m *permissionMemo) set(userID, permission, orgID string, permissions []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.permissions[permissionMemoEntry{userID: userID, permission: permission, orgID: orgID}] = permissions
}
