package redis

import (
	"context"
	"encoding/json"
	"log"
	"ragpilot/model/app"
	"ragpilot/pkg/config"
	"ragpilot/pkg/session"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisInt interface {
	SetSession(session *session.Session)
	DeleteRedisKey(key string) error
	GetRedisKey(key string) (string, int)
	SaveRedis(key string, val any) error
	SaveRedisExp(key string, minutes string, val any) error
	AllowRateLimit(key string, maxRequests int, window time.Duration) (bool, error)
	GetChatHistory(ctx context.Context, sessionID string) (*app.ChatHistory, error)
	SaveChatHistory(ctx context.Context, history *app.ChatHistory) error
	AppendChatMessage(ctx context.Context, sessionID string, message app.ChatMessage) error
}

type Redis struct {
	session *session.Session
	client  *redis.Client
}

func New(session *session.Session, r config.Cache) RedisInt {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     r.Address,
		Password: r.Password,
	})

	_, errPing := redisClient.Ping(session.Ctx).Result()
	if errPing != nil {
		session.LogError("REDIS Not Connected", errPing.Error())
		log.Fatal("redis couldn't connect")
	}
	session.LogInfo("REDIS Connected")
	return &Redis{
		client: redisClient,
	}
}

func (r *Redis) SetSession(s *session.Session) {
	r.session = s
}

/*
Redis Standard Get
*/
func (r *Redis) GetRedisKey(key string) (string, int) {

	val2, err := r.client.Get(r.session.Ctx, key).Result()
	if err == redis.Nil {
		r.session.LogInfo("REDIS Get Key Not Found", key)
		return val2, 1
	} else if err != nil {
		r.session.LogInfo("REDIS Get Key + Error", err.Error())
		return val2, -1

	} else {
		r.session.LogInfo("REDIS Get Key Success", key)
		return val2, 0
	}

}

/*
Redis Standard Set
*/
func (r *Redis) SaveRedis(key string, val any) error {
	var err error
	for i := 0; i < 3; i++ {
		err = r.client.Set(r.session.Ctx, key, val, 0).Err()
		if err == nil {
			r.session.LogInfo("REDIS save key success", key)
			return err
		}
	}
	r.session.LogError("REDIS Save Key "+key+" Error ", err.Error())
	return err
}

/*
Redis Standard Set Expired
*/
func (r *Redis) SaveRedisExp(key string, menit string, val any) error {
	var err error
	for i := 0; i < 3; i++ {
		duration, _ := time.ParseDuration(menit + "s")

		err := r.client.Set(r.session.Ctx, key, val, duration).Err()
		if err == nil {
			r.session.LogInfo("REDIS save key " + key + " success with duration " + duration.String())
			return err
		}
	}
	r.session.LogError("REDIS Save Key "+key+" Error ", err)
	return err
}

func (r *Redis) AllowRateLimit(key string, maxRequests int, window time.Duration) (bool, error) {
	script := `local current = redis.call("INCR", KEYS[1])
if current == 1 then
    redis.call("EXPIRE", KEYS[1], ARGV[1])
end
if current > tonumber(ARGV[2]) then
    return 0
end
return 1`

	result, err := r.client.Eval(r.session.Ctx, script, []string{key}, int(window.Seconds()), maxRequests).Int()
	if err != nil {
		r.session.LogError("REDIS rate limit error", err.Error())
		return false, err
	}

	return result == 1, nil
}

/*
Redis Standard Delete
*/
func (r *Redis) DeleteRedisKey(key string) error {
	var err error
	for i := 0; i < 3; i++ {
		err := r.client.Del(r.session.Ctx, key).Err()
		if err == nil {
			r.session.LogInfo("REDIS Delete key " + key + " success")
			break
		}
	}
	return err
}

/*
Chat History - Get chat history for a session
*/
func (r *Redis) GetChatHistory(ctx context.Context, sessionID string) (*app.ChatHistory, error) {
	historyKey := "chat_history:" + sessionID
	val, err := r.client.Get(ctx, historyKey).Result()
	if err == redis.Nil {
		r.session.LogInfo("Chat history not found for session: " + sessionID)
		// Return empty history if not found
		return &app.ChatHistory{
			SessionID: sessionID,
			Messages:  []app.ChatMessage{},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}, nil
	} else if err != nil {
		r.session.LogError("Error retrieving chat history for session: "+sessionID, err.Error())
		return nil, err
	}

	var history app.ChatHistory
	if err := json.Unmarshal([]byte(val), &history); err != nil {
		r.session.LogError("Error unmarshaling chat history for session: "+sessionID, err.Error())
		return nil, err
	}

	r.session.LogInfo("Retrieved chat history for session: " + sessionID)
	return &history, nil
}

/*
Chat History - Save entire chat history for a session (24-hour expiry)
*/
func (r *Redis) SaveChatHistory(ctx context.Context, history *app.ChatHistory) error {
	if history == nil {
		return nil
	}

	historyKey := "chat_history:" + history.SessionID
	history.UpdatedAt = time.Now()

	historyBytes, err := json.Marshal(history)
	if err != nil {
		r.session.LogError("Error marshaling chat history for session: "+history.SessionID, err.Error())
		return err
	}

	// Set with 24-hour expiry
	duration := 24 * time.Hour
	err = r.client.Set(ctx, historyKey, string(historyBytes), duration).Err()
	if err != nil {
		r.session.LogError("Error saving chat history for session: "+history.SessionID, err.Error())
		return err
	}

	r.session.LogInfo("Saved chat history for session: " + history.SessionID)
	return nil
}

/*
Chat History - Append a single message to chat history
*/
func (r *Redis) AppendChatMessage(ctx context.Context, sessionID string, message app.ChatMessage) error {
	// Get existing history
	history, err := r.GetChatHistory(ctx, sessionID)
	if err != nil {
		return err
	}

	// Add timestamp if not set
	if message.Timestamp.IsZero() {
		message.Timestamp = time.Now()
	}

	// Append the message
	history.Messages = append(history.Messages, message)

	// Save updated history
	return r.SaveChatHistory(ctx, history)
}
