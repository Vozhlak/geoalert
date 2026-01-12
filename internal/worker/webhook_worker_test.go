package worker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Vozhlak/geoalert/internal/domain"

	"log/slog"

	"github.com/Vozhlak/geoalert/internal/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookWorker(t *testing.T) {
	testCases := []struct {
		name             string
		setupWebhook     func() (*httptest.Server, *int32)
		setupQueue       func(redisClient *redis.Client) error
		expectedAttempts int32
		expectSuccess    bool
		timeout          time.Duration
	}{
		{
			name: "successful delivery",
			setupWebhook: func() (*httptest.Server, *int32) {
				var attempts int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					atomic.AddInt32(&attempts, 1)
					w.WriteHeader(http.StatusOK)
				}))
				return server, &attempts
			},
			setupQueue: func(redisClient *redis.Client) error {
				task := domain.WebhookTask{
					Event:              "location_check_with_alert",
					UserID:             "user-123",
					Lat:                55.755,
					Lon:                37.615,
					MatchedIncidentIDs: []string{"inc-1", "inc-2"},
					Timestamp:          time.Now().UTC(),
				}
				taskData, _ := json.Marshal(task)
				return redisClient.RPush(context.Background(), webhookQueueKey, taskData).Err()
			},
			expectedAttempts: 1,
			expectSuccess:    true,
			timeout:          5 * time.Second,
		},
		{
			name: "retry logic - succeeds on second attempt",
			setupWebhook: func() (*httptest.Server, *int32) {
				var attempts int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					current := atomic.AddInt32(&attempts, 1)
					if current <= 1 {
						w.WriteHeader(http.StatusInternalServerError)
						return
					}
					w.WriteHeader(http.StatusOK)
				}))
				return server, &attempts
			},
			setupQueue: func(redisClient *redis.Client) error {
				task := domain.WebhookTask{UserID: "user-123", Lat: 55.755, Lon: 37.615}
				taskData, _ := json.Marshal(task)
				return redisClient.RPush(context.Background(), webhookQueueKey, taskData).Err()
			},
			expectedAttempts: 2,
			expectSuccess:    true,
			timeout:          8 * time.Second,
		},
		{
			name: "max retries exceeded",
			setupWebhook: func() (*httptest.Server, *int32) {
				var attempts int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					atomic.AddInt32(&attempts, 1)
					w.WriteHeader(http.StatusInternalServerError)
				}))
				return server, &attempts
			},
			setupQueue: func(redisClient *redis.Client) error {
				task := domain.WebhookTask{UserID: "user-123", Lat: 55.755, Lon: 37.615}
				taskData, _ := json.Marshal(task)
				return redisClient.RPush(context.Background(), webhookQueueKey, taskData).Err()
			},
			expectedAttempts: int32(maxRetryAttempts),
			expectSuccess:    false,
			timeout:          10 * time.Second,
		},
		{
			name: "invalid JSON in queue",
			setupWebhook: func() (*httptest.Server, *int32) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
				}))
				return server, nil
			},
			setupQueue: func(redisClient *redis.Client) error {
				return redisClient.RPush(context.Background(), webhookQueueKey, "invalid json").Err()
			},
			expectedAttempts: 0,
			expectSuccess:    false,
			timeout:          2 * time.Second,
		},
		{
			name: "http client error - unreachable endpoint",
			setupWebhook: func() (*httptest.Server, *int32) {
				return nil, nil
			},
			setupQueue: func(redisClient *redis.Client) error {
				task := domain.WebhookTask{UserID: "user-123", Lat: 55.755, Lon: 37.615}
				taskData, _ := json.Marshal(task)
				return redisClient.RPush(context.Background(), webhookQueueKey, taskData).Err()
			},
			expectedAttempts: 0,
			expectSuccess:    false,
			timeout:          5 * time.Second,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			redisClient := testutil.TestRedis(t)
			redisClient.FlushAll(context.Background())

			var webhookURL string
			var attemptsPtr *int32
			if tc.name == "http client error - unreachable endpoint" {
				webhookURL = "http://nonexistent:9999"
			} else {
				server, attempts := tc.setupWebhook()
				defer server.Close()
				webhookURL = server.URL
				attemptsPtr = attempts
			}

			// Наполняем очередь
			err := tc.setupQueue(redisClient)
			require.NoError(t, err)

			// Запускаем worker
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()

			worker := NewWebhookWorker(redisClient, webhookURL, slog.Default(), WebhookWorkerConfig{
				RedisTimeout: 1 * time.Second,
			})

			done := make(chan error, 1)
			go func() {
				done <- worker.Start(ctx)
			}()

			// Ждём завершения
			select {
			case <-done:
			case <-time.After(tc.timeout - 1*time.Second):
				cancel()
				<-done
			}

			// Проверяем результаты
			if attemptsPtr != nil {
				assert.Equal(t, tc.expectedAttempts, *attemptsPtr)
			}
		})
	}
}

func TestWebhookWorker_ContextCancellation(t *testing.T) {
	redisClient := testutil.TestRedis(t)
	redisClient.FlushAll(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	worker := NewWebhookWorker(redisClient, "http://dummy", slog.Default(), WebhookWorkerConfig{
		RedisTimeout: 1 * time.Second,
	})

	done := make(chan error, 1)
	go func() {
		err := worker.Start(ctx)
		done <- err
	}()

	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not stop after context cancellation")
	}
}
