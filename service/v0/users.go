package v0

import (
	"context"
	"fmt"

	"github.com/scottd018/access-token-api/api/v0"
)

func (srv *service) CreateUser(ctx context.Context, req *api.UserBase) (api.CreateUserRes, error) {
	srv.mux.Lock()
	defer srv.mux.Unlock()

	user := api.User{
		ID:   api.AttributeUserID(srv.id),
		Name: req.Name,
		Type: req.Type,
	}

	srv.users[srv.id] = user
	srv.id++

	return &api.UserCreateHeaders{Response: user}, nil
}

func (srv *service) GetUser(ctx context.Context, params api.GetUserParams) (api.GetUserRes, error) {
	srv.mux.Lock()
	defer srv.mux.Unlock()

	user, ok := srv.users[int64(params.UserId)]
	if !ok {
		return &api.GetUserNotFound{
			Message: fmt.Sprintf("user [%d] not found", params.UserId),
		}, nil
	}

	return &user, nil
}

func (srv *service) ListUsers(ctx context.Context) (api.ListUsersRes, error) {
	srv.mux.Lock()
	defer srv.mux.Unlock()

	users := api.ListUsersOKApplicationJSON{}

	if len(srv.users) < 1 {
		return &users, nil
	}

	for i := range srv.users {
		users = append(users, srv.users[i])
	}

	return &users, nil
}

func (srv *service) DeleteUser(ctx context.Context, params api.DeleteUserParams) (api.DeleteUserRes, error) {
	srv.mux.Lock()
	defer srv.mux.Unlock()

	user, ok := srv.users[int64(params.UserId)]
	if !ok {
		return &api.DeleteUserNotFound{
			Message: fmt.Sprintf("user [%d] not found", int(params.UserId)),
		}, nil
	}

	delete(srv.users, int64(params.UserId))

	return &user, nil
}
