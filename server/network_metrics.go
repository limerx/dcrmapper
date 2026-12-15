package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/decred/dcrd/chaincfg/v3"
	"github.com/gin-gonic/gin"
)

const (
	bestBlockURL = "https://dcrdata.decred.org/api/block/best"
	dcrPriceURL  = "https://api.coingecko.com/api/v3/simple/price?ids=decred&vs_currencies=usd&include_last_updated_at=true"
)

var metricsHTTPClient = &http.Client{Timeout: 8 * time.Second}

var metricsCache = struct {
	sync.Mutex
	lastAttempt time.Time
	value       networkMetrics
}{}

type networkMetrics struct {
	Height       int64    `json:"height,omitempty"`
	Difficulty   *float64 `json:"difficulty,omitempty"`
	HashRateHPS  *float64 `json:"hash_rate_hps,omitempty"`
	BlockTime    string   `json:"block_time,omitempty"`
	PriceUSD     *float64 `json:"price_usd,omitempty"`
	PriceTime    string   `json:"price_time,omitempty"`
	CollectedAt  string   `json:"collected_at"`
	ChainSource  string   `json:"chain_source"`
	PriceSource  string   `json:"price_source"`
	ChainPresent bool     `json:"chain_present"`
	PricePresent bool     `json:"price_present"`
}

func networkMetricsAPI(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	metricsCache.Lock()
	if time.Since(metricsCache.lastAttempt) >= time.Minute {
		metricsCache.lastAttempt = time.Now()
		// A tab closing must not cancel the shared minute refresh.
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		metricsCache.value = fetchNetworkMetrics(ctx)
		cancel()
	}
	value := metricsCache.value
	metricsCache.Unlock()
	c.JSON(http.StatusOK, value)
}

func readMetricsJSON(ctx context.Context, url string, destination any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "dcrmapper-local/1.0")
	response, err := metricsHTTPClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.New("metrics source unavailable")
	}
	return json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(destination)
}

func estimatedHashRate(difficulty float64) float64 {
	targetSeconds := chaincfg.MainNetParams().TargetTimePerBlock.Seconds()
	return difficulty * math.Exp2(32) / targetSeconds
}

func fetchNetworkMetrics(ctx context.Context) networkMetrics {
	result := networkMetrics{
		ChainSource: "dcrdata", PriceSource: "CoinGecko",
	}
	var block struct {
		Height int64   `json:"height"`
		Diff   float64 `json:"diff"`
		Time   int64   `json:"time"`
	}
	chainErr := readMetricsJSON(ctx, bestBlockURL, &block)
	if chainErr != nil {
		log.Printf("Network metrics: dcrdata unavailable: %v", chainErr)
	}
	if chainErr == nil && block.Height > 0 &&
		block.Diff > 0 && !math.IsNaN(block.Diff) && !math.IsInf(block.Diff, 0) && block.Time > 0 {
		hashRate := estimatedHashRate(block.Diff)
		result.Height = block.Height
		result.Difficulty = &block.Diff
		result.HashRateHPS = &hashRate
		result.BlockTime = time.Unix(block.Time, 0).UTC().Format(time.RFC3339)
		result.ChainPresent = true
	}
	var price struct {
		Decred struct {
			USD           float64 `json:"usd"`
			LastUpdatedAt int64   `json:"last_updated_at"`
		} `json:"decred"`
	}
	priceErr := readMetricsJSON(ctx, dcrPriceURL, &price)
	if priceErr != nil {
		log.Printf("Network metrics: CoinGecko unavailable: %v", priceErr)
	}
	if priceErr == nil &&
		price.Decred.USD > 0 && price.Decred.LastUpdatedAt > 0 &&
		!math.IsNaN(price.Decred.USD) {
		result.PriceUSD = &price.Decred.USD
		result.PriceTime = time.Unix(price.Decred.LastUpdatedAt, 0).UTC().Format(time.RFC3339)
		result.PricePresent = true
	}
	result.CollectedAt = time.Now().UTC().Format(time.RFC3339)
	return result
}
