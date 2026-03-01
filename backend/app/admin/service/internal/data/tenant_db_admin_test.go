package data

import (
	"strings"
	"testing"

	"redhare-admin/pkg/crypto"
)

func TestTenantDBAdmin_EncryptDecryptDSN(t *testing.T) {
	t.Parallel()

	encryptor, err := crypto.NewEncryptor("tenant-dsn-encryption-key")
	if err != nil {
		t.Fatalf("new encryptor failed: %v", err)
	}

	admin := &tenantDBAdmin{
		encryptor: encryptor,
	}

	rawDSN := "host=127.0.0.1 user=tenant dbname=tenant_1001 sslmode=disable"
	encryptedDSN, err := admin.encryptDSN(rawDSN)
	if err != nil {
		t.Fatalf("encrypt dsn failed: %v", err)
	}
	if encryptedDSN == rawDSN {
		t.Fatalf("encrypted dsn should not equal plaintext")
	}
	if !strings.HasPrefix(encryptedDSN, crypto.EncryptedPrefix) {
		t.Fatalf("encrypted dsn should contain %q prefix", crypto.EncryptedPrefix)
	}

	decryptedDSN, err := admin.decryptDSN(encryptedDSN)
	if err != nil {
		t.Fatalf("decrypt dsn failed: %v", err)
	}
	if decryptedDSN != rawDSN {
		t.Fatalf("decrypted dsn mismatch, got %q want %q", decryptedDSN, rawDSN)
	}
}

func TestTenantDBAdmin_DecryptEncryptedDSNWithoutKey(t *testing.T) {
	t.Parallel()

	encryptor, err := crypto.NewEncryptor("tenant-dsn-encryption-key")
	if err != nil {
		t.Fatalf("new encryptor failed: %v", err)
	}
	cipherDSN, err := encryptor.Encrypt("host=db dbname=tenant_1")
	if err != nil {
		t.Fatalf("encrypt dsn failed: %v", err)
	}

	admin := &tenantDBAdmin{}
	_, err = admin.decryptDSN(cipherDSN)
	if err == nil {
		t.Fatal("expected decrypt error when key is missing")
	}
}
