//go:build integration

package awskms

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/IT-TEPPEN/auth/internal/platform/kms"
)

// TestAgainstKMS runs the calls against LocalStack, which answers like AWS KMS, so the request
// shapes and the error types are checked against a real implementation, not only the fake.
func TestAgainstKMS(t *testing.T) {
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "localstack/localstack:4",
			ExposedPorts: []string{"4566/tcp"},
			Env:          map[string]string{"SERVICES": "kms"},
			WaitingFor:   wait.ForHTTP("/_localstack/health").WithPort("4566/tcp"),
		},
		Started: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })
	endpoint, err := c.PortEndpoint(ctx, "4566/tcp", "http")
	if err != nil {
		t.Fatal(err)
	}
	api := awskms.New(awskms.Options{
		Region:       "ap-northeast-1",
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
	})
	newKey := func() string {
		out, err := api.CreateKey(ctx, &awskms.CreateKeyInput{})
		if err != nil {
			t.Fatal(err)
		}
		return aws.ToString(out.KeyMetadata.KeyId)
	}
	service, err := NewWithAPI(api, newKey())
	if err != nil {
		t.Fatal(err)
	}
	e, err := kms.NewEnvelope(service)
	if err != nil {
		t.Fatal(err)
	}
	keyContext := map[string]string{"kid": "k1", "purpose": "standard_access_token"}
	sealed, err := e.Seal(ctx, []byte("secret"), keyContext)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := e.Open(ctx, sealed, keyContext); err != nil || !bytes.Equal(got, []byte("secret")) {
		t.Errorf("Open = %q, %v", got, err)
	}
	if _, err := e.Open(ctx, sealed, map[string]string{"kid": "k2", "purpose": "standard_access_token"}); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("another context: %v", err)
	}
	changed := sealed
	changed.EncryptedKey = append(bytes.Clone(sealed.EncryptedKey[:len(sealed.EncryptedKey)-1]), sealed.EncryptedKey[len(sealed.EncryptedKey)-1]^1)
	if _, err := e.Open(ctx, changed, keyContext); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("changed data key: %v", err)
	}
	other, _ := NewWithAPI(api, newKey())
	if _, err := other.Decrypt(ctx, sealed.EncryptedKey, keyContext); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("another master key: %v", err)
	}
	missing, _ := NewWithAPI(api, "alias/does-not-exist")
	if _, err := missing.GenerateDataKey(ctx, keyContext); err == nil || errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("unknown master key: %v", err)
	}
}
