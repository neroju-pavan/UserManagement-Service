package repositories

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepo struct {
	DB *pgxpool.Pool
}

func NewNotificationRepo(db *pgxpool.Pool) *NotificationRepo {
	return &NotificationRepo{DB: db}

}

