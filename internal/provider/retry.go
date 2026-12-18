package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
)

const (
	defaultLLMMaxAttempts    = 4
	defaultLLMInitialDelay   = 750 * time.Millisecond
	defaultLLMMaxDelay       = 8 * time.Second
	defaultLLMRequestTimeout = 0
)

// RetryConfig controls retry behavior for transient model-provider failures.
// MaxAttempts includes the first request. A value of 1 disables retries.
// RequestTimeout is optional and applies to each request attempt when set.
type RetryConfig struct {
	MaxAttempts    int
	InitialDelay   time.Duration
	MaxDelay       time.Duration
	RequestTimeout time.Duration
}

func chatCompletionWithRetry(ctx context.Context, client openai.Client, params openai.ChatCompletionNewParams, retryConfig RetryConfig) (*openai.ChatCompletion, error) {
	retry := retryConfig.normalized()
	var lastErr error
	for attempt := 1; attempt <= retry.MaxAttempts; attempt++ {
		resp, err := client.Chat.Completions.New(ctx, params)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !shouldRetryProviderError(ctx, err) || attempt == retry.MaxAttempts {
			break
		}

		delay := retry.delay(attempt)
		log.Printf("[Provider] OpenAI-compatible API request failed, retrying attempt %d/%d in %s", attempt+1, retry.MaxAttempts, delay)
		if err := sleepWithContext(ctx, delay); err != nil {
			return nil, fmt.Errorf("OpenAI-compatible API 请求取消: %w", err)
		}
	}

	if retry.MaxAttempts > 1 && shouldRetryProviderError(ctx, lastErr) {
		return nil, fmt.Errorf("OpenAI-compatible API 请求失败（已尝试 %d 次）: %w", retry.MaxAttempts, lastErr)
	}
	return nil, fmt.Errorf("OpenAI-compatible API 请求失败: %w", lastErr)
}

/* boundKeyClient keeps endpoint-bound headers on the original HTTP origin. */
func boundKeyClient() *http.Client {
	return &http.Client{CheckRedirect: func(next *http.Request, via []*http.Request) error {
		origin := via[0].URL
		if len(via) >= 10 || next.URL.Scheme != origin.Scheme || !strings.EqualFold(next.URL.Host, origin.Host) || next.URL.User != nil {
			return http.ErrUseLastResponse
		}
		return nil
	}}
}

/* privateResponseError retains retry classification without retaining the raw SDK error. */
type privateResponseError struct {
	StatusCode int
	reason     string
}

/* Error reveals only safe status metadata. */
func (e privateResponseError) Error() string {
	return fmt.Sprintf("provider request failed (HTTP %d), response hidden because it contains credentials%s", e.StatusCode, e.reason)
}

/* safeClassification retains known recovery signals without copying any response bytes. */
func safeClassification(err error) string {
	var reason string
	if isOpenAIStreamOptionsRejected(err) {
		reason += " · unsupported stream_options"
	} else if IsStreamingUnsupported(err) {
		reason += " · unsupported streaming"
	}
	if isStructuredOutputRejection(err) {
		reason += " · unsupported structured output"
	}
	if IsImageInputUnsupported(err) {
		reason += " · model does not support image input"
	}
	if IsPromptTooLong(err) {
		reason += " · context_length_exceeded"
	}
	return reason
}

/* errTransientResponse preserves the retry decision for a hidden transport error. */
var errTransientResponse = errors.New("temporary provider connection failure")

/* safeProviderError drops reflected credentials before a failed request reaches logs or the UI. */
func safeProviderError(err error, key string) error {
	if err == nil || key == "" {
		return err
	}
	encoded, _ := json.Marshal(key)
	text := err.Error()
	for _, token := range []string{key, string(encoded[1 : len(encoded)-1]), url.QueryEscape(key), url.PathEscape(key)} {
		if strings.Contains(text, token) {
			if code, ok := errorStatusCode(err); ok {
				return privateResponseError{StatusCode: code, reason: safeClassification(err)}
			}
			if errors.Is(err, context.Canceled) {
				return context.Canceled
			}
			if errors.Is(err, context.DeadlineExceeded) {
				return context.DeadlineExceeded
			}
			reason := "provider request failed, response hidden because it contains credentials" + safeClassification(err)
			if shouldRetryProviderError(context.Background(), err) {
				return fmt.Errorf("%s: %w", reason, errTransientResponse)
			}
			return errors.New(reason)
		}
	}
	return err
}

func shouldRetryProviderError(ctx context.Context, err error) bool {
	if err == nil || ctx.Err() != nil {
		return false
	}

	if statusCode, ok := errorStatusCode(err); ok {
		return statusCode == http.StatusRequestTimeout ||
			statusCode == http.StatusConflict ||
			statusCode == http.StatusTooManyRequests ||
			statusCode >= http.StatusInternalServerError
	}

	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, errTransientResponse) || errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err) {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) && (netErr.Timeout() || netErr.Temporary()) {
		return true
	}

	message := strings.ToLower(err.Error())
	for _, token := range []string{
		"tls handshake timeout",
		"i/o timeout",
		"connection reset",
		"connection refused",
		"connection aborted",
		"server closed idle connection",
		"unexpected eof",
		"eof",
		"temporary failure",
	} {
		if strings.Contains(message, token) {
			return true
		}
	}
	return false
}

// IsRetryableProviderError reports whether the provider error matches the
// existing retry policy for transient model-provider failures.
func IsRetryableProviderError(ctx context.Context, err error) bool {
	return shouldRetryProviderError(ctx, err)
}

func errorStatusCode(err error) (int, bool) {
	for err != nil {
		if statusCode, ok := statusCodeFromValue(reflect.ValueOf(err)); ok {
			return statusCode, true
		}
		err = errors.Unwrap(err)
	}
	return 0, false
}

func statusCodeFromValue(value reflect.Value) (int, bool) {
	if !value.IsValid() {
		return 0, false
	}
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return 0, false
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return 0, false
	}
	field := value.FieldByName("StatusCode")
	if !field.IsValid() || !field.CanInt() {
		return 0, false
	}
	return int(field.Int()), true
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c RetryConfig) normalized() RetryConfig {
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = defaultLLMMaxAttempts
	}
	if c.InitialDelay < 0 {
		c.InitialDelay = 0
	}
	if c.InitialDelay == 0 {
		c.InitialDelay = defaultLLMInitialDelay
	}
	if c.MaxDelay < 0 {
		c.MaxDelay = 0
	}
	if c.MaxDelay == 0 {
		c.MaxDelay = defaultLLMMaxDelay
	}
	if c.MaxDelay < c.InitialDelay {
		c.MaxDelay = c.InitialDelay
	}
	return c
}

func (c RetryConfig) delay(attempt int) time.Duration {
	c = c.normalized()
	delay := c.InitialDelay
	for i := 1; i < attempt; i++ {
		delay *= 2
		if delay >= c.MaxDelay {
			return c.MaxDelay
		}
	}
	if delay > c.MaxDelay {
		return c.MaxDelay
	}
	return delay
}

func retryConfigFromEnv() RetryConfig {
	return RetryConfig{
		MaxAttempts:    intFromEnv("VULPINE_LLM_MAX_ATTEMPTS", defaultLLMMaxAttempts),
		InitialDelay:   durationFromEnv("VULPINE_LLM_RETRY_INITIAL_DELAY", defaultLLMInitialDelay),
		MaxDelay:       durationFromEnv("VULPINE_LLM_RETRY_MAX_DELAY", defaultLLMMaxDelay),
		RequestTimeout: durationFromEnv("VULPINE_LLM_REQUEST_TIMEOUT", defaultLLMRequestTimeout),
	}
}

func intFromEnv(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		log.Printf("[Provider] ignoring invalid %s=%q", name, raw)
		return fallback
	}
	return value
}

func durationFromEnv(name string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value < 0 {
		log.Printf("[Provider] ignoring invalid %s=%q", name, raw)
		return fallback
	}
	return value
}
