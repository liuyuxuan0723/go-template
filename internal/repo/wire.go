package repo

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	Open,
	NewInstrumentedUser,
	wire.Bind(new(UserInterface), new(*User)),
)
