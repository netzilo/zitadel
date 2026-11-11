package authz

import (
	"context"
	"errors"
	"testing"

	"github.com/zitadel/zitadel/internal/zerrors"
)

// countingResolver returns the memberships per organisation and counts the searches per organisation.
type countingResolver struct {
	memberships map[string][]*Membership
	err         error
	calls       map[string]int
}

func newCountingResolver(memberships map[string][]*Membership) *countingResolver {
	return &countingResolver{memberships: memberships, calls: make(map[string]int)}
}

func (r *countingResolver) SearchMyMemberships(_ context.Context, orgID string, _ bool) ([]*Membership, error) {
	r.calls[orgID]++
	if r.err != nil {
		return nil, r.err
	}
	return r.memberships[orgID], nil
}

func (r *countingResolver) totalCalls() (total int) {
	for _, calls := range r.calls {
		total += calls
	}
	return total
}

var memoTestRoleMappings = []RoleMapping{
	{Role: "ORG_OWNER", Permissions: []string{"user.read", "org.read"}},
	{Role: "ORG_PROJECT_VIEWER", Permissions: []string{"project.read"}},
	{Role: "PROJECT_OWNER", Permissions: []string{"project.read"}},
}

func memoTestCtx() context.Context {
	return SetCtxData(context.Background(), CtxData{UserID: "caller", OrgID: "org1"})
}

func TestCheckPermission_memo_searchesOncePerOrg(t *testing.T) {
	resolver := newCountingResolver(map[string][]*Membership{
		"org1": {{MemberType: MemberTypeOrganization, AggregateID: "org1", Roles: []string{"ORG_OWNER"}}},
		"org2": {{MemberType: MemberTypeOrganization, AggregateID: "org2", Roles: []string{"ORG_OWNER"}}},
		"org3": {{MemberType: MemberTypeOrganization, AggregateID: "org3", Roles: []string{"ORG_OWNER"}}},
	})
	ctx := WithPermissionMemo(memoTestCtx())

	for _, orgID := range []string{"org1", "org2", "org3"} {
		for _, userID := range []string{"user1", "user2", "user3", "user4", "user5"} {
			if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "user.read", orgID, userID); err != nil {
				t.Fatalf("org %s user %s: unexpected error: %v", orgID, userID, err)
			}
		}
	}

	if resolver.totalCalls() != 3 {
		t.Errorf("expected 3 membership searches for 3 organisations, got %d (%v)", resolver.totalCalls(), resolver.calls)
	}
	for orgID, calls := range resolver.calls {
		if calls != 1 {
			t.Errorf("expected 1 membership search for %s, got %d", orgID, calls)
		}
	}
}

func TestCheckPermission_memo_separatesPermissions(t *testing.T) {
	resolver := newCountingResolver(map[string][]*Membership{
		"org1": {{MemberType: MemberTypeOrganization, AggregateID: "org1", Roles: []string{"ORG_OWNER"}}},
	})
	ctx := WithPermissionMemo(memoTestCtx())

	if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "user.read", "org1", "user1"); err != nil {
		t.Fatalf("user.read: unexpected error: %v", err)
	}
	// the caller has no project.read, the kept user.read must not be used for it
	if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "project.read", "org1", "project1"); !zerrors.IsPermissionDenied(err) {
		t.Fatalf("project.read: expected permission denied, got %v", err)
	}
	if resolver.calls["org1"] != 2 {
		t.Errorf("expected one membership search per permission, got %d", resolver.calls["org1"])
	}
}

func TestCheckPermission_withoutMemo_searchesOnEachCheck(t *testing.T) {
	resolver := newCountingResolver(map[string][]*Membership{
		"org1": {{MemberType: MemberTypeOrganization, AggregateID: "org1", Roles: []string{"ORG_OWNER"}}},
	})
	ctx := memoTestCtx()

	for _, userID := range []string{"user1", "user2", "user3", "user4", "user5"} {
		if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "user.read", "org1", userID); err != nil {
			t.Fatalf("user %s: unexpected error: %v", userID, err)
		}
	}

	if resolver.calls["org1"] != 5 {
		t.Errorf("expected 5 membership searches without memo, got %d", resolver.calls["org1"])
	}
}

// TestCheckPermission_memo_sameResults runs the same sequence of checks with and without memo and expects equal results.
func TestCheckPermission_memo_sameResults(t *testing.T) {
	memberships := map[string][]*Membership{
		// allowed on all users of the organisation
		"org1": {{MemberType: MemberTypeOrganization, AggregateID: "org1", Roles: []string{"ORG_OWNER"}}},
		// memberships without the requested permission
		"org2": {{MemberType: MemberTypeOrganization, AggregateID: "org2", Roles: []string{"ORG_PROJECT_VIEWER"}}},
		// permission only on a specific resource
		"org3": {{MemberType: MemberTypeProject, AggregateID: "org3", ObjectID: "project1", Roles: []string{"PROJECT_OWNER"}}},
		// permission on a specific resource and on the organisation
		"org4": {
			{MemberType: MemberTypeProject, AggregateID: "org4", ObjectID: "project1", Roles: []string{"PROJECT_OWNER"}},
			{MemberType: MemberTypeOrganization, AggregateID: "org4", Roles: []string{"ORG_PROJECT_VIEWER"}},
		},
		// org5 has no memberships at all
	}
	type check struct {
		permission string
		orgID      string
		resourceID string
	}
	checks := []check{
		{"user.read", "org1", "user1"},
		{"user.read", "org1", "user2"},
		{"user.read", "org1", ""},
		{"user.read", "org2", "user1"},
		{"user.read", "org2", "user2"},
		{"project.read", "org3", "project1"},
		{"project.read", "org3", "project2"},
		{"project.read", "org3", "project1"},
		{"project.read", "org3", ""},
		{"project.read", "org4", "project1"},
		{"project.read", "org4", "project2"},
		{"user.read", "org5", "user1"},
		{"user.read", "org5", "user2"},
		{"user.read", "org1", "user3"},
	}

	run := func(ctx context.Context) []error {
		resolver := newCountingResolver(memberships)
		results := make([]error, len(checks))
		for i, c := range checks {
			results[i] = CheckPermission(ctx, resolver, memoTestRoleMappings, c.permission, c.orgID, c.resourceID)
		}
		return results
	}
	want := run(memoTestCtx())
	got := run(WithPermissionMemo(memoTestCtx()))

	for i, c := range checks {
		if (want[i] == nil) != (got[i] == nil) {
			t.Errorf("check %d %+v: without memo %v, with memo %v", i, c, want[i], got[i])
			continue
		}
		if want[i] == nil {
			continue
		}
		if zerrors.IsPermissionDenied(want[i]) != zerrors.IsPermissionDenied(got[i]) ||
			zerrors.IsNotFound(want[i]) != zerrors.IsNotFound(got[i]) ||
			want[i].Error() != got[i].Error() {
			t.Errorf("check %d %+v: without memo %v, with memo %v", i, c, want[i], got[i])
		}
	}

	// guard the expectations of the cases above
	expectAllowed := map[int]bool{0: true, 1: true, 2: true, 5: true, 7: true, 8: true, 9: true, 10: true, 13: true}
	for i := range checks {
		if expectAllowed[i] != (want[i] == nil) {
			t.Errorf("check %d %+v: expected allowed=%v, got %v", i, checks[i], expectAllowed[i], want[i])
		}
	}
}

func TestCheckPermission_memo_doesNotKeepErrors(t *testing.T) {
	resolver := newCountingResolver(map[string][]*Membership{
		"org1": {{MemberType: MemberTypeOrganization, AggregateID: "org1", Roles: []string{"ORG_OWNER"}}},
	})
	ctx := WithPermissionMemo(memoTestCtx())

	searchErr := errors.New("search failed")
	resolver.err = searchErr
	if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "user.read", "org1", "user1"); !errors.Is(err, searchErr) {
		t.Fatalf("expected search error, got %v", err)
	}

	resolver.err = nil
	if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "user.read", "org1", "user2"); err != nil {
		t.Fatalf("expected the search to be repeated after an error, got %v", err)
	}
	if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "user.read", "org1", "user3"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolver.calls["org1"] != 2 {
		t.Errorf("expected 2 membership searches (failed and repeated), got %d", resolver.calls["org1"])
	}

	// no memberships is an error as well and is searched again
	if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "user.read", "org2", "user1"); !zerrors.IsNotFound(err) {
		t.Fatalf("expected not found, got %v", err)
	}
	if err := CheckPermission(ctx, resolver, memoTestRoleMappings, "user.read", "org2", "user2"); !zerrors.IsNotFound(err) {
		t.Fatalf("expected not found, got %v", err)
	}
	// each check without memberships searches twice (second time with trigger)
	if resolver.calls["org2"] != 4 {
		t.Errorf("expected 4 membership searches for the organisation without memberships, got %d", resolver.calls["org2"])
	}
}
