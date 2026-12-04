package repo

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	Open,
	NewUser,
	wire.Bind(new(UserInterface), new(*User)),
)
