package v0

import (
	"sync"

	"github.com/scottd018/access-token-api/api/v0"
)

type service struct {
	id  int64
	mux sync.Mutex

	users        map[int64]api.User
	accessTokens map[int64][]api.AccessToken
}

func NewService() (*service, error) {
	return &service{
		mux:          sync.Mutex{},
		users:        make(map[int64]api.User),
		accessTokens: make(map[int64][]api.AccessToken),
	}, nil
}
