package command

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"

	"github.com/zitadel/zitadel/internal/domain"
	"github.com/zitadel/zitadel/internal/eventstore"
	"github.com/zitadel/zitadel/internal/repository/org"
	"github.com/zitadel/zitadel/internal/repository/user"
	"github.com/zitadel/zitadel/internal/zerrors"
)

func TestCommands_userStateForAuthentication(t *testing.T) {
	signedOutAt := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	type args struct {
		ctx           context.Context
		userID        string
		resourceOwner string
		authTime      time.Time
		userErrorID   string
		orgErrorID    string
	}
	tests := []struct {
		name       string
		eventstore func(*testing.T) *eventstore.Eventstore
		args       args
		wantErr    func(error) bool
	}{
		{
			name: "user not active",
			eventstore: expectEventstore(
				expectFilter(
					user.NewHumanAddedEvent(
						context.Background(),
						&user.NewAggregate("userID", "org1").Aggregate,
						"username",
						"firstname",
						"lastname",
						"nickname",
						"displayname",
						language.English,
						domain.GenderUnspecified,
						"email",
						false,
					),
					user.NewUserDeactivatedEvent(
						context.Background(),
						&user.NewAggregate("userID", "org1").Aggregate,
					),
				),
			),
			args: args{
				ctx:           context.Background(),
				userID:        "userID",
				resourceOwner: "org1",
				userErrorID:   "TEST-1",
				orgErrorID:    "TEST-1-ORG",
			},
			wantErr: zerrors.IsPreconditionFailed,
		},
		{
			name: "org not active",
			eventstore: expectEventstore(
				expectFilter(
					user.NewHumanAddedEvent(
						context.Background(),
						&user.NewAggregate("userID", "org1").Aggregate,
						"username",
						"firstname",
						"lastname",
						"nickname",
						"displayname",
						language.English,
						domain.GenderUnspecified,
						"email",
						false,
					),
				),
				expectFilter(
					org.NewOrgAddedEvent(context.Background(),
						&org.NewAggregate("org1").Aggregate,
						"org"),
					org.NewOrgDeactivatedEvent(context.Background(),
						&org.NewAggregate("org1").Aggregate),
				),
			),
			args: args{
				ctx:           context.Background(),
				userID:        "userID",
				resourceOwner: "org1",
				userErrorID:   "TEST-2",
				orgErrorID:    "TEST-2-ORG",
			},
			wantErr: zerrors.IsPreconditionFailed,
		},
		{
			name: "success",
			eventstore: expectEventstore(
				expectFilter(
					user.NewHumanAddedEvent(
						context.Background(),
						&user.NewAggregate("userID", "org1").Aggregate,
						"username",
						"firstname",
						"lastname",
						"nickname",
						"displayname",
						language.English,
						domain.GenderUnspecified,
						"email",
						false,
					),
				),
				expectFilter(
					org.NewOrgAddedEvent(context.Background(),
						&org.NewAggregate("org1").Aggregate,
						"org"),
				),
			),
			args: args{
				ctx:           context.Background(),
				userID:        "userID",
				resourceOwner: "org1",
				userErrorID:   "TEST-3",
				orgErrorID:    "TEST-3-ORG",
			},
		},
		{
			name: "authenticated before the org's users were signed out",
			eventstore: expectEventstore(
				expectFilter(
					user.NewHumanAddedEvent(
						context.Background(),
						&user.NewAggregate("userID", "org1").Aggregate,
						"username",
						"firstname",
						"lastname",
						"nickname",
						"displayname",
						language.English,
						domain.GenderUnspecified,
						"email",
						false,
					),
				),
				expectFilter(
					org.NewOrgAddedEvent(context.Background(),
						&org.NewAggregate("org1").Aggregate,
						"org"),
					eventFromEventPusherWithCreationDate(
						org.NewOrgUsersSignedOutEvent(context.Background(), &org.NewAggregate("org1").Aggregate),
						signedOutAt,
					),
				),
			),
			args: args{
				ctx:           context.Background(),
				userID:        "userID",
				resourceOwner: "org1",
				authTime:      signedOutAt.Add(-time.Minute),
				userErrorID:   "TEST-4",
				orgErrorID:    "TEST-4-ORG",
			},
			wantErr: zerrors.IsPreconditionFailed,
		},
		{
			name: "authenticated after the org's users were signed out",
			eventstore: expectEventstore(
				expectFilter(
					user.NewHumanAddedEvent(
						context.Background(),
						&user.NewAggregate("userID", "org1").Aggregate,
						"username",
						"firstname",
						"lastname",
						"nickname",
						"displayname",
						language.English,
						domain.GenderUnspecified,
						"email",
						false,
					),
				),
				expectFilter(
					org.NewOrgAddedEvent(context.Background(),
						&org.NewAggregate("org1").Aggregate,
						"org"),
					eventFromEventPusherWithCreationDate(
						org.NewOrgUsersSignedOutEvent(context.Background(), &org.NewAggregate("org1").Aggregate),
						signedOutAt,
					),
				),
			),
			args: args{
				ctx:           context.Background(),
				userID:        "userID",
				resourceOwner: "org1",
				authTime:      signedOutAt.Add(time.Minute),
				userErrorID:   "TEST-5",
				orgErrorID:    "TEST-5-ORG",
			},
		},
		{
			name: "signed out, no authentication time",
			eventstore: expectEventstore(
				expectFilter(
					user.NewHumanAddedEvent(
						context.Background(),
						&user.NewAggregate("userID", "org1").Aggregate,
						"username",
						"firstname",
						"lastname",
						"nickname",
						"displayname",
						language.English,
						domain.GenderUnspecified,
						"email",
						false,
					),
				),
				expectFilter(
					org.NewOrgAddedEvent(context.Background(),
						&org.NewAggregate("org1").Aggregate,
						"org"),
					eventFromEventPusherWithCreationDate(
						org.NewOrgUsersSignedOutEvent(context.Background(), &org.NewAggregate("org1").Aggregate),
						signedOutAt,
					),
				),
			),
			args: args{
				ctx:           context.Background(),
				userID:        "userID",
				resourceOwner: "org1",
				userErrorID:   "TEST-6",
				orgErrorID:    "TEST-6-ORG",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Commands{
				eventstore: tt.eventstore(t),
			}
			got, err := c.userStateForAuthentication(tt.args.ctx, tt.args.userID, tt.args.resourceOwner, tt.args.authTime, tt.args.userErrorID, tt.args.orgErrorID)
			if tt.wantErr != nil {
				require.Error(t, err)
				require.True(t, tt.wantErr(err))
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, "userID", got.AggregateID)
		})
	}
}
