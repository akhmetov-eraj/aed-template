package adapters

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"server/internal/features/auth/application"
	"server/internal/features/auth/domain"

	"github.com/redis/go-redis/v9"
)

type RefreshStore struct {
	Rdb *redis.Client
}

var _ application.RefreshTokenStore = (*RefreshStore)(nil)

type refreshRecord struct {
	UserID string `json:"userId"`
	Used   bool   `json:"used"`
}

func (s *RefreshStore) Set(ctx context.Context, token string, userID domain.UserID, ttl time.Duration) error {
	h := sha256.Sum256([]byte(token))
	key := "rt:" + hex.EncodeToString(h[:])
	b, _ := json.Marshal(refreshRecord{UserID: string(userID), Used: false})
	return s.Rdb.Set(ctx, key, b, ttl).Err()
}

func (s *RefreshStore) Get(ctx context.Context, token string) (domain.UserID, error) {
	h := sha256.Sum256([]byte(token))
	key := "rt:" + hex.EncodeToString(h[:])
	v, err := s.Rdb.Get(ctx, key).Bytes()
	if err != nil {
		return "", err
	}
	if len(v) == 0 {
		return "", errors.New("not found")
	}
	var rec refreshRecord
	if err := json.Unmarshal(v, &rec); err != nil {
		return "", err
	}
	return domain.UserID(rec.UserID), nil
}

func (s *RefreshStore) Delete(ctx context.Context, token string) error {
	h := sha256.Sum256([]byte(token))
	key := "rt:" + hex.EncodeToString(h[:])
	return s.Rdb.Del(ctx, key).Err()
}

func (s *RefreshStore) ConsumeAndRotate(ctx context.Context, oldToken, newToken string, ttl time.Duration) (domain.UserID, error) {
	oldH := sha256.Sum256([]byte(oldToken))
	oldKey := "rt:" + hex.EncodeToString(oldH[:])
	newH := sha256.Sum256([]byte(newToken))
	newKey := "rt:" + hex.EncodeToString(newH[:])

	// Lua: load old record, must exist and not used; then mark used and set new record.
	script := redis.NewScript(`
local old = redis.call('GET', KEYS[1])
if not old then return {err='not_found'} end
local rec = cjson.decode(old)
if rec.used == true then return {err='replay'} end
rec.used = true
redis.call('SET', KEYS[1], cjson.encode(rec), 'KEEPTTL')
local newrec = { userId = rec.userId, used = false }
redis.call('SET', KEYS[2], cjson.encode(newrec), 'PX', ARGV[1])
return rec.userId
`)

	ms := ttl.Milliseconds()
	res, err := script.Run(ctx, s.Rdb, []string{oldKey, newKey}, ms).Result()
	if err != nil {
		return "", err
	}
	uid, ok := res.(string)
	if !ok || uid == "" {
		return "", errors.New("invalid")
	}
	return domain.UserID(uid), nil
}
