package login

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zitadel/zitadel/internal/idp/providers/ldap"
)

// An unknown username and a wrong password look the same on the LDAP login.
func TestLDAPLoginError(t *testing.T) {
	require.Equal(t, ldap.ErrFailedLogin, ldapLoginError(ldap.ErrNoSingleUser))
	require.Equal(t, ldap.ErrFailedLogin, ldapLoginError(ldap.ErrFailedLogin))
	other := errors.New("connection refused")
	require.Equal(t, other, ldapLoginError(other))
}
