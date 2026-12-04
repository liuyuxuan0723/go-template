package usecase

import (
	"github.com/google/wire"

	"github.com/liuyuxuan0723/go-template/internal/usecase/user"
)

var ProviderSet = wire.NewSet(user.NewInstrumented, wire.Bind(new(user.Interface), new(*user.Service)))
