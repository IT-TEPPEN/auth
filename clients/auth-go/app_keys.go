package teppenauth

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
)

type appKeys struct {
	approved *appKey // nil if there is none
	// next is the key to be approved next; the approved one stays in use until then. nil if there is none.
	next *appKey
}

// appKeyRepository keeps the app's keys in the key store, from which every process of the app goes on.
type appKeyRepository struct {
	appID    string
	store    KeyStore
	changing sync.Mutex
}

type storedAppKeys struct {
	AppID       string  `json:"app_id"`
	ApprovedKey *string `json:"approved_key"`
	NextKey     *string `json:"next_key"`
}

// find: keys that cannot be read are no keys, and the app goes on by having a new one approved.
func (r *appKeyRepository) find(ctx context.Context) (appKeys, error) {
	text, err := r.store.Read(ctx)
	if err != nil || text == "" {
		return appKeys{}, err
	}
	var stored storedAppKeys
	unread := json.Unmarshal([]byte(text), &stored)
	if unread == nil && stored.AppID != r.appID {
		slog.Error("teppen-auth: the key store holds the keys of another app", "app", stored.AppID)
		return appKeys{}, nil
	}
	var keys appKeys
	for pem, key := range map[*string]**appKey{stored.ApprovedKey: &keys.approved, stored.NextKey: &keys.next} {
		if pem != nil && unread == nil {
			*key, unread = parseAppKey(*pem)
		}
	}
	if unread != nil {
		slog.Error("teppen-auth: the app's keys in the key store cannot be read") // without the error: it could quote the secret
		return appKeys{}, nil
	}
	return keys, nil
}

// findNext returns the next key as stored, whichever process made it: another would be approved in vain.
func (r *appKeyRepository) findNext(ctx context.Context) (*appKey, error) {
	keys, err := r.find(ctx)
	if err == nil && keys.next == nil {
		err = errors.New("アプリの鍵を保存できません。KeyStore の Write で書いたものを、Read で読めるか確かめてください")
	}
	return keys.next, err
}

// makeNext makes the next key unless there is one: a key an owner requested the approval of must stay.
func (r *appKeyRepository) makeNext(ctx context.Context) error {
	r.changing.Lock()
	defer r.changing.Unlock()
	keys, err := r.find(ctx)
	if err != nil || keys.next != nil {
		return err
	}
	if keys.next, err = generateAppKey(); err != nil {
		return err
	}
	return r.save(ctx, keys)
}

// approveNext does nothing unless key is still the next one.
func (r *appKeyRepository) approveNext(ctx context.Context, key *appKey) error {
	r.changing.Lock()
	defer r.changing.Unlock()
	keys, err := r.find(ctx)
	if err != nil || !key.is(keys.next) {
		return err
	}
	return r.save(ctx, appKeys{approved: keys.next})
}

func (r *appKeyRepository) save(ctx context.Context, keys appKeys) error {
	stored := storedAppKeys{AppID: r.appID}
	if keys.approved != nil {
		pem, err := keys.approved.pem()
		if err != nil {
			return err
		}
		stored.ApprovedKey = &pem
	}
	if keys.next != nil {
		pem, err := keys.next.pem()
		if err != nil {
			return err
		}
		stored.NextKey = &pem
	}
	text, err := json.Marshal(stored)
	if err != nil {
		return err
	}
	return r.store.Write(ctx, string(text))
}
