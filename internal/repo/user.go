package repo

import (
	"context"
	"database/sql"
	"time"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"gorm.io/gen/field"
	"gorm.io/gorm"

	"github.com/liuyuxuan0723/go-template/internal/entity"
	"github.com/liuyuxuan0723/go-template/internal/entity/gen"
	apperrors "github.com/liuyuxuan0723/go-template/internal/errors"
)

var _ UserInterface = (*User)(nil)

type User struct {
	query  *gen.Query
	tracer trace.Tracer
}

func NewUser(db *gorm.DB) *User {
	return NewInstrumentedUser(db, noop.Tracer{})
}

func NewInstrumentedUser(db *gorm.DB, tracer trace.Tracer) *User {
	return &User{query: gen.Use(db), tracer: tracer}
}

func (r *User) Create(ctx context.Context, user entity.User) (_ entity.User, err error) {
	ctx, span := r.tracer.Start(ctx, "repo.user.Create")
	defer finishSpan(span, &err)

	if err := r.query.User.WithContext(ctx).Create(&user); err != nil {
		return entity.User{}, apperrors.FromQuery("create user", err)
	}
	return toUser(&user), nil
}

func (r *User) Get(ctx context.Context, id int64) (_ entity.User, err error) {
	ctx, span := r.tracer.Start(ctx, "repo.user.Get")
	defer finishSpan(span, &err)

	q := r.query.User
	record, err := q.WithContext(ctx).Where(q.ID.Eq(id)).First()
	if err != nil {
		return entity.User{}, apperrors.FromQuery("get user", err)
	}
	return toUser(record), nil
}

func (r *User) Find(ctx context.Context, condition UserQuery) (_ Page[entity.User], err error) {
	ctx, span := r.tracer.Start(ctx, "repo.user.Find")
	defer finishSpan(span, &err)

	params, err := condition.Page.Normalize()
	if err != nil {
		return Page[entity.User]{}, err
	}

	page := Page[entity.User]{Number: params.Number, Size: params.Size, Items: []entity.User{}}
	err = transaction(ctx, r.query, func(tx *gen.Query) error {
		q := tx.User
		users := q.WithContext(ctx)
		if condition.Name != "" {
			users = users.Where(q.Name.Eq(condition.Name))
		}
		if condition.Email != "" {
			users = users.Where(q.Email.Eq(condition.Email))
		}
		if condition.Status != "" {
			users = users.Where(q.Status.Eq(string(condition.Status)))
		}

		total, err := users.Count()
		if err != nil {
			return err
		}
		page.Total = total
		if int64(params.Offset()) >= total {
			return nil
		}

		records, err := users.Order(q.ID).Offset(params.Offset()).Limit(params.Size).Find()
		if err != nil {
			return err
		}
		page.Items = make([]entity.User, 0, len(records))
		for _, record := range records {
			page.Items = append(page.Items, toUser(record))
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return Page[entity.User]{}, apperrors.FromQuery("find users", err)
	}
	return page, nil
}

func (r *User) Update(ctx context.Context, id int64, user entity.User) (_ entity.User, err error) {
	ctx, span := r.tracer.Start(ctx, "repo.user.Update")
	defer finishSpan(span, &err)

	q := r.query.User
	return r.update(ctx, id, nil, q.Name.Value(user.Name), q.Email.Value(user.Email))
}

func (r *User) SetStatus(ctx context.Context, id int64, status entity.UserStatus) (_ entity.User, err error) {
	ctx, span := r.tracer.Start(ctx, "repo.user.SetStatus")
	defer finishSpan(span, &err)

	q := r.query.User
	return r.update(ctx, id, q.Status.Neq(string(status)), q.Status.Value(string(status)))
}

func (r *User) Delete(ctx context.Context, id int64) (err error) {
	ctx, span := r.tracer.Start(ctx, "repo.user.Delete")
	defer finishSpan(span, &err)

	q := r.query.User
	result, err := q.WithContext(ctx).Where(q.ID.Eq(id)).Delete()
	if err != nil {
		return apperrors.FromQuery("delete user", err)
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (r *User) update(ctx context.Context, id int64, condition field.Expr, assignments ...field.AssignExpr) (entity.User, error) {
	var updated entity.User
	err := transaction(ctx, r.query, func(tx *gen.Query) error {
		q := tx.User
		assignments = append(assignments, q.UpdatedAt.Value(time.Now()))
		update := q.WithContext(ctx).Where(q.ID.Eq(id))
		if condition != nil {
			update = update.Where(condition)
		}

		if _, err := update.UpdateSimple(assignments...); err != nil {
			return err
		}

		record, err := q.WithContext(ctx).Where(q.ID.Eq(id)).First()
		if err != nil {
			return err
		}
		updated = toUser(record)
		return nil
	})
	if err != nil {
		return entity.User{}, apperrors.FromQuery("update user", err)
	}
	return updated, nil
}

func toUser(record *entity.User) entity.User {
	user := *record
	user.CreatedAt = user.CreatedAt.UTC()
	user.UpdatedAt = user.UpdatedAt.UTC()

	return user
}
