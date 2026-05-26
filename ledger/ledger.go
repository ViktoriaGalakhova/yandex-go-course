//go:build !solution

package ledger

import (
	"context"
	"database/sql"
	"strings"

	_ "github.com/jackc/pgx/v4/stdlib"
)

type ledgerDB struct {
	db *sql.DB
}

func New(ctx context.Context, dsn string) (Ledger, error) {
	connStr := dsn
	if !strings.Contains(connStr, "sslmode=") {
		connStr += " sslmode=disable"
	}

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	_, err = db.ExecContext(ctx, `
		create table if not exists accounts (
			id      text primary key,
			balance bigint not null
		)
	`)
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	return &ledgerDB{db: db}, nil
}

func (l *ledgerDB) CreateAccount(ctx context.Context, id ID) error {
	_, err := l.db.ExecContext(ctx,
		"insert into accounts(id, balance) values($1, 0)",
		string(id),
	)
	return err
}

func (l *ledgerDB) GetBalance(ctx context.Context, id ID) (Money, error) {
	var raw int64
	err := l.db.QueryRowContext(ctx,
		"select balance from accounts where id = $1",
		string(id),
	).Scan(&raw)
	if err != nil {
		return 0, err
	}
	return Money(raw), nil
}

func (l *ledgerDB) Deposit(ctx context.Context, id ID, amount Money) error {
	switch {
	case amount < 0:
		return ErrNegativeAmount
	case amount == 0:
		return nil
	}

	res, err := l.db.ExecContext(ctx,
		"update accounts set balance = balance + $2 where id = $1",
		string(id), int64(amount),
	)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (l *ledgerDB) Withdraw(ctx context.Context, id ID, amount Money) error {
	switch {
	case amount < 0:
		return ErrNegativeAmount
	case amount == 0:
		return nil
	}

	res, err := l.db.ExecContext(ctx,
		"update accounts set balance = balance - $2 where id = $1 and balance >= $2",
		string(id), int64(amount),
	)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNoMoney
	}

	return nil
}

func (l *ledgerDB) Transfer(ctx context.Context, from, to ID, amount Money) error {
	switch {
	case amount < 0:
		return ErrNegativeAmount
	case amount == 0 || from == to:
		return nil
	}

	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	leftID, rightID := from, to
	swapped := false
	if leftID > rightID {
		leftID, rightID = rightID, leftID
		swapped = true
	}

	leftBal, err := loadBalanceForUpdate(ctx, tx, leftID)
	if err != nil {
		return err
	}
	rightBal, err := loadBalanceForUpdate(ctx, tx, rightID)
	if err != nil {
		return err
	}

	var fromBal, toBal Money
	switch {
	case !swapped:
		fromBal, toBal = leftBal, rightBal
	default:
		fromBal, toBal = rightBal, leftBal
	}

	if fromBal < amount {
		return ErrNoMoney
	}

	fromBal -= amount
	toBal += amount

	var newLeft, newRight Money
	switch {
	case !swapped:
		newLeft, newRight = fromBal, toBal
	default:
		newLeft, newRight = toBal, fromBal
	}

	if err := updateBalance(ctx, tx, leftID, newLeft); err != nil {
		return err
	}
	if err := updateBalance(ctx, tx, rightID, newRight); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (l *ledgerDB) Close() error {
	return l.db.Close()
}

func loadBalanceForUpdate(ctx context.Context, tx *sql.Tx, id ID) (Money, error) {
	var raw int64
	err := tx.QueryRowContext(ctx,
		"select balance from accounts where id = $1 for update",
		string(id),
	).Scan(&raw)
	if err != nil {
		return 0, err
	}
	return Money(raw), nil
}

func updateBalance(ctx context.Context, tx *sql.Tx, id ID, balance Money) error {
	_, err := tx.ExecContext(ctx,
		"update accounts set balance = $2 where id = $1",
		string(id), int64(balance),
	)
	return err
}
