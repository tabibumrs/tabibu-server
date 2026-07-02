package cmd

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	_ "modernc.org/sqlite"
)

func TestNewEmailAndSMSSenderCanBeDisabled(t *testing.T) {
	emailSender, err := newEmailSender(context.TODO(), config.EmailConfig{}, nil, nil)
	if err != nil {
		t.Fatalf("newEmailSender returned error: %v", err)
	}
	if emailSender != nil {
		t.Fatalf("expected nil email sender when provider is disabled, got %T", emailSender)
	}

	smsSender, err := newSMSSender(config.SMSConfig{}, nil, nil)
	if err != nil {
		t.Fatalf("newSMSSender returned error: %v", err)
	}
	if smsSender != nil {
		t.Fatalf("expected nil sms sender when provider is disabled, got %T", smsSender)
	}
}

func TestNewBrokerDefaultsToSQLite(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "broker.db")
	sqliteDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	t.Cleanup(func() {
		_ = sqliteDB.Close()
	})

	b, err := newBroker(config.BrokerConfig{}, sqliteDB, nil, nil)
	if err != nil {
		t.Fatalf("newBroker returned error: %v", err)
	}
	if b == nil {
		t.Fatal("expected sqlite broker, got nil")
	}
}
