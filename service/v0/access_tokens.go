package v0

import (
	"context"
	"fmt"

	"github.com/scottd018/access-token-api/api/v0"
)

func (srv *service) CreateUserAccessToken(ctx context.Context, params api.CreateUserAccessTokenParams) (api.CreateUserAccessTokenRes, error) {
	srv.mux.Lock()
	defer srv.mux.Unlock()

	accessToken := api.AccessToken{
		ID:          api.NewOptAttributeAccessTokenID(api.AttributeAccessTokenID(srv.id)),
		State:       api.NewOptAttributeAccessTokenState(api.AttributeAccessTokenStateActive),
		AccessToken: api.NewOptAttributeAccessTokenString(api.AttributeAccessTokenString("test")),
	}

	srv.accessTokens[int64(params.UserId)] = append(srv.accessTokens[int64(params.UserId)], accessToken)
	srv.id++

	return &accessToken, nil
}

func (srv *service) ListUserAccessTokens(ctx context.Context, params api.ListUserAccessTokensParams) (api.ListUserAccessTokensRes, error) {
	srv.mux.Lock()
	defer srv.mux.Unlock()

	// return if the user is not found
	_, ok := srv.users[int64(params.UserId)]
	if !ok {
		return &api.ListUserAccessTokensNotFound{
			Message: fmt.Sprintf("user [%d] not found", params.UserId),
		}, nil
	}

	accessTokens := srv.accessTokens[int64(params.UserId)]

	response := make(api.ListUserAccessTokensOKApplicationJSON, 0, len(accessTokens))
	for i := range accessTokens {
		response = append(response, api.AccessTokenBase{
			ID:    accessTokens[i].ID,
			State: accessTokens[i].State,
		})
	}

	return &response, nil
}

func (srv *service) UpdateUserAccessToken(ctx context.Context, req *api.AccessTokenBase, params api.UpdateUserAccessTokenParams) (api.UpdateUserAccessTokenRes, error) {
	srv.mux.Lock()
	defer srv.mux.Unlock()

	// return if the user is not found
	if _, ok := srv.users[int64(params.UserId)]; !ok {
		return &api.UpdateUserAccessTokenNotFound{
			Message: fmt.Sprintf("user [%d] not found", params.UserId),
		}, nil
	}

	// return if the access token is not found
	accessTokenIndex := getAccessTokenIndex(int64(params.AccessTokenId), srv.accessTokens[int64(params.UserId)])
	if accessTokenIndex == -1 {
		return &api.UpdateUserAccessTokenNotFound{
			Message: fmt.Sprintf("access token [%d] not found", params.AccessTokenId),
		}, nil
	}

	// update the access token
	accessToken := srv.accessTokens[int64(params.UserId)][accessTokenIndex]
	accessToken.SetState(req.State)

	srv.accessTokens[int64(params.UserId)][accessTokenIndex] = accessToken

	return &api.AccessTokenBase{
		ID:    accessToken.ID,
		State: accessToken.State,
	}, nil
}

func (srv *service) DeleteUserAccessToken(ctx context.Context, params api.DeleteUserAccessTokenParams) (api.DeleteUserAccessTokenRes, error) {
	srv.mux.Lock()
	defer srv.mux.Unlock()

	// return if the user is not found
	if _, ok := srv.users[int64(params.UserId)]; !ok {
		return &api.DeleteUserAccessTokenNotFound{
			Message: fmt.Sprintf("user [%d] not found", params.UserId),
		}, nil
	}

	// return if the access token is not found
	accessTokenIndex := getAccessTokenIndex(int64(params.AccessTokenId), srv.accessTokens[int64(params.UserId)])
	if accessTokenIndex == -1 {
		return &api.DeleteUserAccessTokenNotFound{
			Message: fmt.Sprintf("access token [%d] not found", params.AccessTokenId),
		}, nil
	}

	// remove the access token
	accessToken := srv.accessTokens[int64(params.UserId)][accessTokenIndex]
	if accessToken.State.Value != api.AttributeAccessTokenStateRevoked {
		return &api.DeleteUserAccessTokenConflict{
			Message: fmt.Sprintf("access token [%d] must be in a 'revoked' state to delete", int(params.AccessTokenId)),
		}, nil
	}

	srv.accessTokens[int64(params.UserId)] = append(
		srv.accessTokens[int64(params.UserId)][:accessTokenIndex],
		srv.accessTokens[int64(params.UserId)][accessTokenIndex+1:]...,
	)

	return &api.AccessTokenBase{
		ID:    accessToken.ID,
		State: accessToken.State,
	}, nil
}

func getAccessTokenIndex(accessTokenId int64, accessTokens []api.AccessToken) int {
	for i, accessToken := range accessTokens {
		if accessToken.ID.Value == api.AttributeAccessTokenID(accessTokenId) {
			return i
		}
	}

	return -1
}
