package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserModel = (*customUserModel)(nil)

type (
	// UserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserModel.
	UserModel interface {
		userModel
		withSession(session sqlx.Session) UserModel

		FindOneByNameAndNotDeleted(ctx context.Context, name string) (*User, error)
		UpdatePassword(ctx context.Context, newPassword string, userId int64) error
		FindById(ctx context.Context, userId int64) (*User, error)
	}

	customUserModel struct {
		*defaultUserModel
	}
)

// NewUserModel returns a model for the database table.
func NewUserModel(conn sqlx.SqlConn) UserModel {
	return &customUserModel{
		defaultUserModel: newUserModel(conn),
	}
}

func (m *customUserModel) withSession(session sqlx.Session) UserModel {
	return NewUserModel(sqlx.NewSqlConnFromSession(session))
}

func (m *customUserModel) FindOneByNameAndNotDeleted(ctx context.Context, name string) (*User, error) {
	var resp User

	query := fmt.Sprintf(
		"select %s from %s where `name` = ? and `is_deleted` = 0 limit 1",
		userRows,
		m.table,
	)

	err := m.conn.QueryRowCtx(
		ctx,
		&resp,
		query,
		name,
	)

	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *customUserModel) UpdatePassword(ctx context.Context, newPassword string, userId int64) error {
	query := fmt.Sprintf(
		"update %s set `password` = ?, `updated_time` = now() where `id` = ? and `is_deleted` = 0",
		m.table,
	)
	_, err := m.conn.ExecCtx(ctx, query, newPassword, userId)

	return err
}

func (m *customUserModel) FindById(ctx context.Context, userId int64) (*User, error) {

	query := fmt.Sprintf("select %s from %s where `id` = ? and `is_deleted` = 0", userRows, m.table)

	var resp User

	err := m.conn.QueryRowCtx(ctx, &resp, query, userId)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}
