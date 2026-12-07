package eventstore

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
)

func Test_isSetupNotExecutedError_legacyPushMismatch(t *testing.T) {
	mismatch := &pgconn.PgError{Code: "42804", Message: "structure of query does not match function result type"}

	oid := command2Type.OID
	t.Cleanup(func() { command2Type.OID = oid })

	command2Type.OID = 0
	assert.True(t, isSetupNotExecutedError(mismatch), "before step 40 a mismatching legacy push falls back to insert")

	command2Type.OID = 1
	assert.False(t, isSetupNotExecutedError(mismatch), "after step 40 the error is returned")
}
