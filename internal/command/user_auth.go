package command

import (
	"context"
	"time"

	"github.com/zitadel/zitadel/internal/domain"
	"github.com/zitadel/zitadel/internal/telemetry/tracing"
	"github.com/zitadel/zitadel/internal/zerrors"
)

// userStateForAuthentication checks that the user and its organization may authenticate. With
// authTime (when the user authenticated) set, an authentication from before the organization's
// users were signed out is refused.
func (c *Commands) userStateForAuthentication(ctx context.Context, userID, resourceOwner string, authTime time.Time, userErrorID, orgErrorID string) (_ *UserV2WriteModel, err error) {
	ctx, span := tracing.NewSpan(ctx)
	defer func() { span.EndWithError(err) }()

	userStateModel, err := c.userStateWriteModel(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !userStateModel.UserState.IsEnabled() {
		return nil, zerrors.ThrowPreconditionFailed(nil, userErrorID, "Errors.User.NotActive")
	}
	if err := c.checkOrgActiveForAuthentication(ctx, resourceOwner, authTime, orgErrorID); err != nil {
		return nil, err
	}
	return userStateModel, nil
}

// checkActorNotSignedOut refuses an impersonation whose actor authenticated before the users of
// the actor's organization were signed out.
func (c *Commands) checkActorNotSignedOut(ctx context.Context, actor *domain.TokenActor, authTime time.Time) (err error) {
	ctx, span := tracing.NewSpan(ctx)
	defer func() { span.EndWithError(err) }()

	if actor == nil || actor.UserID == "" || authTime.IsZero() {
		return nil
	}
	actorModel, err := c.userStateWriteModel(ctx, actor.UserID)
	if err != nil {
		return err
	}
	if actorModel.ResourceOwner == "" {
		return nil
	}
	orgWriteModel, err := c.getOrgWriteModelByID(ctx, actorModel.ResourceOwner)
	if err != nil {
		return err
	}
	if orgWriteModel.UsersSignedOutAt.After(authTime) {
		return zerrors.ThrowPreconditionFailed(nil, "OIDCS-aS1gO", "Errors.Session.Terminated")
	}
	return nil
}

func (c *Commands) checkOrgActiveForAuthentication(ctx context.Context, orgID string, authTime time.Time, errorID string) (err error) {
	ctx, span := tracing.NewSpan(ctx)
	defer func() { span.EndWithError(err) }()

	orgWriteModel, err := c.getOrgWriteModelByID(ctx, orgID)
	if err != nil {
		return err
	}
	if !orgWriteModel.State.IsActive() {
		return zerrors.ThrowPreconditionFailed(nil, errorID, "Errors.User.NotActive")
	}
	if !authTime.IsZero() && orgWriteModel.UsersSignedOutAt.After(authTime) {
		return zerrors.ThrowPreconditionFailed(nil, errorID, "Errors.Session.Terminated")
	}
	return nil
}
