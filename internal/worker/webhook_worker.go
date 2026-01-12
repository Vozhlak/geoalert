package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/Vozhlak/geoalert/internal/domain"
	"github.com/redis/go-redis/v9"
)

const (
	webhookQueueKey       = "webhook_queue"
	maxRetryAttempts      = 3
	baseRetryDelaySeconds = 1
)

type WebhookWorkerConfig struct {
	RedisTimeout time.Duration
}

type WebhookWorker struct {
	redis        *redis.Client
	webhookURL   string
	logger       *slog.Logger
	client       *http.Client
	redisTimeout time.Duration
}

func NewWebhookWorker(redis *redis.Client, webhookURL string, logger *slog.Logger, cfg WebhookWorkerConfig) *WebhookWorker {
	return &WebhookWorker{
		redis:      redis,
		webhookURL: webhookURL,
		logger:     logger,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		redisTimeout: cfg.RedisTimeout,
	}
}

func (w *WebhookWorker) Start(ctx context.Context) error {
	w.logger.Info("webhook worker started", "queue", webhookQueueKey)

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("webhook worker stopped")
			return nil
		default:
			result, err := w.redis.BLPop(ctx, w.redisTimeout, webhookQueueKey).Result()

			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					w.logger.Info("webhook worker stopped due to context cancellation")
					return nil
				}
				if errors.Is(err, redis.Nil) {
					continue
				}
				w.logger.Error("failed to pop from webhook queue", "error", err)

				time.Sleep(time.Second)
				continue
			}

			if len(result) < 2 {
				w.logger.Warn("invalid BLPop result", "result", result)
				continue
			}

			taskData := result[1]
			if err = w.processTask(ctx, taskData); err != nil {
				w.logger.Error("failed to process webhook task", "error", err)
			}
		}
	}
}

func (w *WebhookWorker) processTask(ctx context.Context, data string) error {
	var task domain.WebhookTask
	if err := json.Unmarshal([]byte(data), &task); err != nil {
		w.logger.Error("failed to unmarshal webhook task", "data", data, "error", err)
		return err
	}

	if err := w.sendWithRetry(ctx, &task); err != nil {
		w.logger.Error("webhook delivery failed after retries", "user_id", task.UserID, "error", err)
	}

	return nil
}

func (w *WebhookWorker) sendWithRetry(ctx context.Context, task *domain.WebhookTask) error {
	var lastErr error

	for attempt := 1; attempt <= maxRetryAttempts; attempt++ {
		err := w.send(ctx, task)
		if err == nil {
			w.logger.Info("webhook delivered",
				"user_id", task.UserID,
				"attempt", attempt,
				"url", w.webhookURL)
			return nil
		}

		lastErr = err
		w.logger.Warn("webhook delivery failed, retrying...",
			"attempt", attempt,
			"max_attempts", maxRetryAttempts,
			"error", err.Error())

		if attempt < maxRetryAttempts {
			delay := time.Duration(baseRetryDelaySeconds<<uint(attempt-1)) * time.Second
			time.Sleep(delay)
		}
	}

	return fmt.Errorf("webhook failed after %d attempts: %w", maxRetryAttempts, lastErr)
}

func (w *WebhookWorker) send(ctx context.Context, task *domain.WebhookTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("marshal task: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", w.webhookURL, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "geoalert-webhook-worker/1.0")

	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 300 {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}
