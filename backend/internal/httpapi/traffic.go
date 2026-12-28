package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/store"
)

const (
	trafficQueueCapacity = 1024
	trafficBatchSize     = 50
	trafficFlushInterval = 500 * time.Millisecond
	trafficRetentionDays = 30
	trafficCleanupEvery  = time.Hour
	trafficWriteTimeout  = 5 * time.Second
)

type trafficMetaContextKey struct{}

type trafficMeta struct {
	mu          sync.Mutex
	userID      string
	rateLimited bool
}

func (m *trafficMeta) setUserID(id string) {
	if id == "" {
		return
	}
	m.mu.Lock()
	m.userID = id
	m.mu.Unlock()
}

func (m *trafficMeta) setRateLimited() {
	m.mu.Lock()
	m.rateLimited = true
	m.mu.Unlock()
}

func (m *trafficMeta) snapshot() (userID string, rateLimited bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.userID, m.rateLimited
}

func markTrafficUser(r *http.Request, userID string) {
	if meta, ok := r.Context().Value(trafficMetaContextKey{}).(*trafficMeta); ok {
		meta.setUserID(userID)
	}
}

func markTrafficRateLimited(r *http.Request) {
	if meta, ok := r.Context().Value(trafficMetaContextKey{}).(*trafficMeta); ok {
		meta.setRateLimited()
	}
}

// TrafficWriter persists batches of HTTP traffic logs and prunes expired records.
type TrafficWriter interface {
	InsertTrafficLogs(ctx context.Context, logs []store.TrafficLogInput) error
	DeleteTrafficLogsBefore(ctx context.Context, cutoff time.Time, limit int) (int64, error)
}

// TrafficRecorder buffers request logs asynchronously so DB latency never blocks API calls.
type TrafficRecorder struct {
	writer TrafficWriter
	logger *slog.Logger
	queue  chan store.TrafficLogInput
	done   chan struct{}
	once   sync.Once
}

// NewTrafficRecorder starts a background worker that batches inserts into traffic_logs.
func NewTrafficRecorder(writer TrafficWriter, logger *slog.Logger) *TrafficRecorder {
	r := &TrafficRecorder{
		writer: writer,
		logger: logger,
		queue:  make(chan store.TrafficLogInput, trafficQueueCapacity),
		done:   make(chan struct{}),
	}
	go r.run()
	return r
}

// Record enqueues one request event without blocking the caller.
func (r *TrafficRecorder) Record(entry store.TrafficLogInput) {
	if r == nil {
		return
	}
	select {
	case r.queue <- entry:
	default:
		r.logger.Warn("traffic log queue full, dropping event", "path", entry.Path)
	}
}

// Close stops accepting new events and flushes pending logs before returning.
func (r *TrafficRecorder) Close() {
	if r == nil {
		return
	}
	r.once.Do(func() {
		close(r.queue)
		<-r.done
	})
}

func (r *TrafficRecorder) run() {
	defer close(r.done)

	flushTicker := time.NewTicker(trafficFlushInterval)
	defer flushTicker.Stop()

	cleanupTicker := time.NewTicker(trafficCleanupEvery)
	defer cleanupTicker.Stop()

	batch := make([]store.TrafficLogInput, 0, trafficBatchSize)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), trafficWriteTimeout)
		if err := r.writer.InsertTrafficLogs(ctx, batch); err != nil {
			r.logger.Error("failed persisting traffic logs", "count", len(batch), "error", err)
		}
		cancel()
		batch = batch[:0]
	}

	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), trafficWriteTimeout)
		cutoff := config.Now().AddDate(0, 0, -trafficRetentionDays)
		deleted, err := r.writer.DeleteTrafficLogsBefore(ctx, cutoff, 5000)
		cancel()
		if err != nil {
			r.logger.Error("failed cleaning old traffic logs", "error", err)
			return
		}
		if deleted > 0 {
			r.logger.Info("cleaned old traffic logs", "deleted", deleted)
		}
	}

	for {
		select {
		case evt, ok := <-r.queue:
			if !ok {
				flush()
				return
			}
			batch = append(batch, evt)
			if len(batch) >= trafficBatchSize {
				flush()
			}
		case <-flushTicker.C:
			flush()
		case <-cleanupTicker.C:
			cleanup()
		}
	}
}

func shouldSkipTrafficLog(r *http.Request, status int) bool {
	if r.Method == http.MethodOptions {
		return true
	}
	if r.URL.Path == "/api/health" {
		return true
	}
	// Avoid polluting user traffic stats when admin dashboards refresh overview,
	// while still capturing unauthorized probes (401/403/429/5xx).
	if r.URL.Path == "/api/admin/overview" && status < http.StatusBadRequest {
		return true
	}
	return !strings.HasPrefix(r.URL.Path, "/api/")
}

func withTrafficCapture(recorder *TrafficRecorder, resolveIP func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		meta := &trafficMeta{}
		reqWithMeta := r.WithContext(context.WithValue(r.Context(), trafficMetaContextKey{}, meta))

		start := config.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, reqWithMeta)

		if recorder == nil || shouldSkipTrafficLog(reqWithMeta, rec.status) {
			return
		}

		userID, rateLimited := meta.snapshot()
		if rec.status == http.StatusTooManyRequests {
			rateLimited = true
		}

		var uidPtr *string
		if userID != "" {
			u := userID
			uidPtr = &u
		}

		recorder.Record(store.TrafficLogInput{
			UserID:        uidPtr,
			IPAddress:     resolveIP(reqWithMeta),
			Method:        reqWithMeta.Method,
			Path:          reqWithMeta.URL.Path,
			StatusCode:    rec.status,
			DurationMS:    int(time.Since(start).Milliseconds()),
			IsRateLimited: rateLimited,
			UserAgent:     reqWithMeta.UserAgent(),
			CreatedAt:     start,
		})
	})
}
