// Package awskms is the production KeyService: the master key never leaves AWS KMS, which only
// wraps and unwraps data keys (ADR-021 §5). The task role needs kms:GenerateDataKey and
// kms:Decrypt on that one key, nothing else.
package awskms

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"

	"github.com/IT-TEPPEN/auth/internal/platform/kms"
)

// API is the part of the AWS KMS client used here.
type API interface {
	GenerateDataKey(ctx context.Context, in *awskms.GenerateDataKeyInput, opts ...func(*awskms.Options)) (*awskms.GenerateDataKeyOutput, error)
	Decrypt(ctx context.Context, in *awskms.DecryptInput, opts ...func(*awskms.Options)) (*awskms.DecryptOutput, error)
}

type KeyService struct {
	api   API
	keyID string
}

var _ kms.KeyService = (*KeyService)(nil)

var errNoKeyID = errors.New("KMS_KEY_ID が設定されていません")

// New uses the default AWS configuration: on ECS, the task role and AWS_REGION. keyID
// (KMS_KEY_ID) is a key ID, key ARN, alias name or alias ARN.
func New(ctx context.Context, keyID string) (*KeyService, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("AWS の設定を読めません: %w", err)
	}
	return NewWithAPI(awskms.NewFromConfig(cfg), keyID)
}

func NewWithAPI(api API, keyID string) (*KeyService, error) {
	if keyID == "" {
		return nil, errNoKeyID
	}
	return &KeyService{api: api, keyID: keyID}, nil
}

func (s *KeyService) GenerateDataKey(ctx context.Context, encryptionContext map[string]string) (kms.DataKey, error) {
	out, err := s.api.GenerateDataKey(ctx, &awskms.GenerateDataKeyInput{
		KeyId:             aws.String(s.keyID),
		KeySpec:           types.DataKeySpecAes256,
		EncryptionContext: encryptionContext,
	})
	if err != nil {
		return kms.DataKey{}, fmt.Errorf("KMS でデータ鍵を作れません: %w", err)
	}
	if len(out.Plaintext) != kms.DataKeySize || len(out.CiphertextBlob) == 0 {
		clear(out.Plaintext)
		return kms.DataKey{}, errors.New("KMS の応答のデータ鍵が正しくありません")
	}
	return kms.DataKey{Plaintext: out.Plaintext, Encrypted: out.CiphertextBlob}, nil
}

// Decrypt names the key, so that a data key wrapped by another KMS key is refused instead of
// being decrypted with whatever key it names.
func (s *KeyService) Decrypt(ctx context.Context, encryptedKey []byte, encryptionContext map[string]string) ([]byte, error) {
	out, err := s.api.Decrypt(ctx, &awskms.DecryptInput{
		KeyId:             aws.String(s.keyID),
		CiphertextBlob:    encryptedKey,
		EncryptionContext: encryptionContext,
	})
	var invalid *types.InvalidCiphertextException
	var incorrect *types.IncorrectKeyException
	switch {
	case errors.As(err, &invalid), errors.As(err, &incorrect):
		// changed, another context, or another master key
		return nil, kms.ErrDecrypt
	case err != nil:
		// unreachable, access denied, key disabled, ...: not the data's fault
		return nil, fmt.Errorf("KMS でデータ鍵を復号できません: %w", err)
	}
	if len(out.Plaintext) != kms.DataKeySize {
		clear(out.Plaintext)
		return nil, kms.ErrDecrypt
	}
	return out.Plaintext, nil
}
