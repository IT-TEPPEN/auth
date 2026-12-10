package awskms

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"

	"github.com/IT-TEPPEN/auth/internal/platform/kms"
)

// fakeAPI checks what is sent to KMS and answers like it: a data key decrypts only with the key
// and the encryption context it was made with.
type fakeAPI struct {
	plaintext []byte
	wrapped   map[string]fakeWrap
	err       error // returned by every call, like KMS that is unreachable
}

type fakeWrap struct {
	keyID   string
	context map[string]string
}

func (f *fakeAPI) GenerateDataKey(_ context.Context, in *awskms.GenerateDataKeyInput, _ ...func(*awskms.Options)) (*awskms.GenerateDataKeyOutput, error) {
	if f.err != nil {
		return nil, f.err
	}
	if in.KeySpec != types.DataKeySpecAes256 {
		return nil, errors.New("unexpected key spec")
	}
	blob := []byte("blob-" + aws.ToString(in.KeyId))
	f.wrapped = map[string]fakeWrap{string(blob): {aws.ToString(in.KeyId), maps.Clone(in.EncryptionContext)}}
	return &awskms.GenerateDataKeyOutput{Plaintext: bytes.Clone(f.plaintext), CiphertextBlob: blob}, nil
}

func (f *fakeAPI) Decrypt(_ context.Context, in *awskms.DecryptInput, _ ...func(*awskms.Options)) (*awskms.DecryptOutput, error) {
	if f.err != nil {
		return nil, f.err
	}
	w, ok := f.wrapped[string(in.CiphertextBlob)]
	switch {
	case !ok, !maps.Equal(w.context, in.EncryptionContext):
		return nil, &types.InvalidCiphertextException{}
	case w.keyID != aws.ToString(in.KeyId):
		return nil, &types.IncorrectKeyException{}
	}
	return &awskms.DecryptOutput{Plaintext: bytes.Clone(f.plaintext)}, nil
}

const keyID = "alias/auth"

var keyContext = map[string]string{"kid": "k1"}

func newService(t *testing.T, api API) *KeyService {
	t.Helper()
	s, err := NewWithAPI(api, keyID)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestEnvelopeWithAWSKMS(t *testing.T) {
	ctx := context.Background()
	e, err := kms.NewEnvelope(newService(t, &fakeAPI{plaintext: bytes.Repeat([]byte{3}, kms.DataKeySize)}))
	if err != nil {
		t.Fatal(err)
	}
	s, err := e.Seal(ctx, []byte("secret"), keyContext)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := e.Open(ctx, s, keyContext); err != nil || string(got) != "secret" {
		t.Errorf("Open = %q, %v", got, err)
	}
	if _, err := e.Open(ctx, s, map[string]string{"kid": "k2"}); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("another context: %v", err)
	}
}

func TestDecryptRefusesAnotherKey(t *testing.T) {
	ctx := context.Background()
	api := &fakeAPI{plaintext: bytes.Repeat([]byte{3}, kms.DataKeySize)}
	dk, err := newService(t, api).GenerateDataKey(ctx, keyContext)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := NewWithAPI(api, "alias/other")
	if _, err := other.Decrypt(ctx, dk.Encrypted, keyContext); !errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("err = %v", err)
	}
}

// KMS being unreachable or refusing access is not bad data: it must not look like ErrDecrypt.
func TestKMSFailuresAreNotDecryptErrors(t *testing.T) {
	down := errors.New("connection refused")
	s := newService(t, &fakeAPI{err: down})
	if _, err := s.GenerateDataKey(context.Background(), keyContext); !errors.Is(err, down) {
		t.Errorf("GenerateDataKey: %v", err)
	}
	_, err := s.Decrypt(context.Background(), []byte("blob"), keyContext)
	if !errors.Is(err, down) || errors.Is(err, kms.ErrDecrypt) {
		t.Errorf("Decrypt: %v", err)
	}
}

func TestDataKeyOfTheWrongSize(t *testing.T) {
	s := newService(t, &fakeAPI{plaintext: make([]byte, 16)})
	if _, err := s.GenerateDataKey(context.Background(), keyContext); err == nil {
		t.Error("a 16-byte data key was accepted")
	}
}

func TestNeedsAKeyID(t *testing.T) {
	if _, err := NewWithAPI(&fakeAPI{}, ""); err == nil {
		t.Error("no error without a key ID")
	}
}
