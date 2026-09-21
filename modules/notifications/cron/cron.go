package cron

import (
	"github.com/tabibumrs/tabibu-server/modules/notifications/repo"
	"github.com/tabibumrs/tabibu-server/pkg/notify"
)

type Manager struct {
	repo     repo.Repository
	email    notify.EmailSender
}

func New(r repo.Repository, email notify.EmailSender) *Manager {
	return &Manager{
		repo:  r,
		email: email,
	}
}
