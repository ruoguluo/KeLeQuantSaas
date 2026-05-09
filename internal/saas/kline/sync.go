package kline

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	DefaultBinanceBaseURL = "https://api.binance.com"
	MaxKlinesPerRequest   = 1000
)

// BinanceFetcher fetches K-line data from Binance public API.
type BinanceFetcher struct {
	baseURL    string
	httpClient *http.Client
}

// NewBinanceFetcher creates a fetcher with the given base URL.
func NewBinanceFetcher(baseURL string) *BinanceFetcher {
	return &BinanceFetcher{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// FetchKlines fetches klines from Binance. startTime is Unix ms (0 = from earliest).
func (f *BinanceFetcher) FetchKlines(ctx context.Context, symbol, interval string, startTime int64, limit int) ([]store.KLine, error) {
	url := fmt.Sprintf("%s/api/v3/klines?symbol=%s&interval=%s&limit=%d",
		f.baseURL, symbol, interval, limit)
	if startTime > 0 {
		url += fmt.Sprintf("&startTime=%d", startTime)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch klines: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("binance API error %d: %s", resp.StatusCode, string(body))
	}

	var raw [][]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return parseBinanceKlines(raw, symbol, interval), nil
}

// parseBinanceKlines converts Binance's array-of-arrays format to KLine structs.
func parseBinanceKlines(raw [][]interface{}, symbol, interval string) []store.KLine {
	klines := make([]store.KLine, 0, len(raw))
	for _, entry := range raw {
		if len(entry) < 6 {
			continue
		}
		kl := store.KLine{
			Symbol:   symbol,
			Interval: interval,
			OpenTime: int64(entry[0].(float64)),
			Open:     parseFloat(entry[1]),
			High:     parseFloat(entry[2]),
			Low:      parseFloat(entry[3]),
			Close:    parseFloat(entry[4]),
			Volume:   parseFloat(entry[5]),
		}
		klines = append(klines, kl)
	}
	return klines
}

func parseFloat(v interface{}) float64 {
	switch val := v.(type) {
	case string:
		f, _ := strconv.ParseFloat(val, 64)
		return f
	case float64:
		return val
	default:
		return 0
	}
}

// SyncService manages continuous K-line synchronization.
type SyncService struct {
	db       *gorm.DB
	fetcher  *BinanceFetcher
	logger   *zap.Logger
	symbol   string
	interval string
}

// NewSyncService creates a K-line sync service.
func NewSyncService(db *gorm.DB, fetcher *BinanceFetcher, logger *zap.Logger, symbol, interval string) *SyncService {
	return &SyncService{
		db:       db,
		fetcher:  fetcher,
		logger:   logger,
		symbol:   symbol,
		interval: interval,
	}
}

// Backfill fetches all historical klines from the given start time to now.
// It resumes from the latest bar already in the database.
func (s *SyncService) Backfill(ctx context.Context) error {
	// Find the latest bar in DB
	var latest store.KLine
	result := s.db.Where("symbol = ? AND interval = ?", s.symbol, s.interval).
		Order("open_time DESC").
		First(&latest)

	var startTime int64
	if result.Error != nil {
		// No data yet, start from Binance's earliest available
		startTime = 0
		s.logger.Info("No existing klines found, starting full backfill")
	} else {
		// Resume from the bar after the latest
		startTime = latest.OpenTime + 1
		s.logger.Info("Resuming backfill",
			zap.Int64("from_ms", startTime),
			zap.Time("from_time", time.UnixMilli(startTime)))
	}

	totalInserted := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		klines, err := s.fetcher.FetchKlines(ctx, s.symbol, s.interval, startTime, MaxKlinesPerRequest)
		if err != nil {
			return fmt.Errorf("fetch klines at %d: %w", startTime, err)
		}

		if len(klines) == 0 {
			break
		}

		// Upsert to handle duplicates gracefully
		if err := s.upsertKlines(klines); err != nil {
			return fmt.Errorf("upsert klines: %w", err)
		}

		totalInserted += len(klines)
		lastBar := klines[len(klines)-1]
		startTime = lastBar.OpenTime + 1

		s.logger.Info("Backfill progress",
			zap.Int("batch_size", len(klines)),
			zap.Int("total_inserted", totalInserted),
			zap.Time("latest_bar", time.UnixMilli(lastBar.OpenTime)))

		// If we got fewer than the limit, we've reached the end
		if len(klines) < MaxKlinesPerRequest {
			break
		}

		// Rate limiting: sleep briefly between requests
		time.Sleep(200 * time.Millisecond)
	}

	s.logger.Info("Backfill complete", zap.Int("total_bars", totalInserted))
	return nil
}

// SyncLatest fetches the most recent completed bar and inserts it.
func (s *SyncService) SyncLatest(ctx context.Context) error {
	// Fetch the last 2 bars (current incomplete + previous completed)
	klines, err := s.fetcher.FetchKlines(ctx, s.symbol, s.interval, 0, 2)
	if err != nil {
		return fmt.Errorf("fetch latest: %w", err)
	}

	if len(klines) == 0 {
		return nil
	}

	return s.upsertKlines(klines)
}

func (s *SyncService) upsertKlines(klines []store.KLine) error {
	if len(klines) == 0 {
		return nil
	}

	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "symbol"}, {Name: "interval"}, {Name: "open_time"}},
		DoNothing: true,
	}).CreateInBatches(klines, 500).Error
}

// RunContinuousSync starts a loop that syncs the latest bar every interval.
func (s *SyncService) RunContinuousSync(ctx context.Context, checkInterval time.Duration) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("K-line sync service stopped")
			return
		case <-ticker.C:
			if err := s.SyncLatest(ctx); err != nil {
				s.logger.Error("Failed to sync latest kline", zap.Error(err))
			}
		}
	}
}
