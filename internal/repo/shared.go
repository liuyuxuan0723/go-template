package repo

import (
	"context"
	"database/sql"

	"github.com/liuyuxuan0723/go-template/internal/entity/gen"
)

func transaction(ctx context.Context, query *gen.Query, run func(*gen.Query) error, opts ...*sql.TxOptions) error {
	return gen.Use(query.UnderlyingDB().WithContext(ctx)).Transaction(run, opts...)
}
