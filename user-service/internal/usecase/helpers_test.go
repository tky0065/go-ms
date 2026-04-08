package usecase_test

import (
"crypto/rand"
"crypto/rsa"
"crypto/x509"
"encoding/pem"
"os"
"testing"
"time"

"golang.org/x/crypto/bcrypt"

"github.com/tky0065/go-ms-user-service/internal/token"
)

// newTestTokenManager creates a real token.Manager backed by temp RSA key files.
func newTestTokenManager(t *testing.T) *token.Manager {
t.Helper()

privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
if err != nil {
t.Fatalf("generate rsa key: %v", err)
}

privFile := tempPEMFile(t, "private-*.pem", pem.EncodeToMemory(&pem.Block{
Type:  "RSA PRIVATE KEY",
Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
}))

pubDER, _ := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
pubFile := tempPEMFile(t, "public-*.pem", pem.EncodeToMemory(&pem.Block{
Type:  "PUBLIC KEY",
Bytes: pubDER,
}))

mgr, err := token.NewManager(privFile, pubFile, 15*time.Minute)
if err != nil {
t.Fatalf("new token manager: %v", err)
}
return mgr
}

func tempPEMFile(t *testing.T, pattern string, data []byte) string {
t.Helper()
f, err := os.CreateTemp("", pattern)
if err != nil {
t.Fatal(err)
}
t.Cleanup(func() { os.Remove(f.Name()) })
if _, err := f.Write(data); err != nil {
t.Fatal(err)
}
f.Close()
return f.Name()
}

func mustHash(password string) string {
h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
if err != nil {
panic(err)
}
return string(h)
}
