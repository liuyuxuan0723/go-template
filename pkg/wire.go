package pkg

import (
	"github.com/google/wire"

	"github.com/liuyuxuan0723/go-template/pkg/s3"
)

var ProviderSet = wire.NewSet(
	s3.New,
	wire.Bind(new(s3.Interface), new(*s3.Client)),
)
