package exchange

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	binanceLiveURL    = "https://api.binance.com"
	binanceSandboxURL = "https://testnet.binance.vision"
)

// OrderSide represents the side of a market order.
type OrderSide string

const (
	SideBuy  OrderSide = "BUY"
	SideSell OrderSide = "SELL"
)

// OrderRequest describes a spot market order to place.
type OrderRequest struct {
	Symbol        string    // e.g. "BTCUSDT"
	Side          OrderSide // BUY or SELL
	AmountUSDT    string    // For BUY: quoteOrderQty (spend exact USDT amount)
	QuantityAsset string    // For SELL: quantity (sell exact asset amount)
}

// OrderResult contains the outcome of a filled market order.
type OrderResult struct {
	OrderID       int64
	ClientOrderID string
	FilledQty     float64 // total executed base asset quantity
	FilledPrice   float64 // average fill price
	Fee           float64 // total commission across all fills
	Status        string
}

// Balance represents a single asset balance on the exchange.
type Balance struct {
	Asset     string
	Available string
	Locked    string
}

// BinanceClient is a minimal Binance REST API v3 client for spot market orders.
type BinanceClient struct {
	apiKey    string
	secretKey string
	baseURL   string
	client    *http.Client
}

// NewBinanceClient creates a new Binance client.
// If sandbox is true, requests go to the testnet.
func NewBinanceClient(apiKey, secretKey string, sandbox bool) *BinanceClient {
	base := binanceLiveURL
	if sandbox {
		base = binanceSandboxURL
	}
	return &BinanceClient{
		apiKey:    apiKey,
		secretKey: secretKey,
		baseURL:   base,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// sign computes the HMAC-SHA256 signature of the query string.
func (c *BinanceClient) sign(queryString string) string {
	mac := hmac.New(sha256.New, []byte(c.secretKey))
	mac.Write([]byte(queryString))
	return hex.EncodeToString(mac.Sum(nil))
}

// PlaceOrder submits a spot MARKET order and returns the fill result.
func (c *BinanceClient) PlaceOrder(req OrderRequest) (*OrderResult, error) {
	params := url.Values{}
	params.Set("symbol", req.Symbol)
	params.Set("side", string(req.Side))
	params.Set("type", "MARKET")

	switch req.Side {
	case SideBuy:
		if req.AmountUSDT == "" {
			return nil, fmt.Errorf("AmountUSDT is required for BUY orders")
		}
		params.Set("quoteOrderQty", req.AmountUSDT)
	case SideSell:
		if req.QuantityAsset == "" {
			return nil, fmt.Errorf("QuantityAsset is required for SELL orders")
		}
		params.Set("quantity", req.QuantityAsset)
	default:
		return nil, fmt.Errorf("unsupported order side: %s", req.Side)
	}

	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))
	signature := c.sign(params.Encode())
	params.Set("signature", signature)

	endpoint := c.baseURL + "/api/v3/order"
	httpReq, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(params.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create order request: %w", err)
	}
	httpReq.Header.Set("X-MBX-APIKEY", c.apiKey)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("execute order request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read order response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(body, resp.StatusCode)
	}

	var raw orderResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse order response: %w", err)
	}

	return raw.toResult()
}

// GetBalances returns all asset balances with non-zero free or locked amounts.
func (c *BinanceClient) GetBalances() ([]Balance, error) {
	params := url.Values{}
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))
	signature := c.sign(params.Encode())
	params.Set("signature", signature)

	endpoint := c.baseURL + "/api/v3/account?" + params.Encode()
	httpReq, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create account request: %w", err)
	}
	httpReq.Header.Set("X-MBX-APIKEY", c.apiKey)

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("execute account request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read account response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, parseAPIError(body, resp.StatusCode)
	}

	var raw accountResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse account response: %w", err)
	}

	var balances []Balance
	for _, b := range raw.Balances {
		if b.Free != "0.00000000" && b.Free != "0" || b.Locked != "0.00000000" && b.Locked != "0" {
			balances = append(balances, Balance{
				Asset:     b.Asset,
				Available: b.Free,
				Locked:    b.Locked,
			})
		}
	}
	return balances, nil
}

// --- Internal response types ---

type orderResponse struct {
	OrderID       int64       `json:"orderId"`
	ClientOrderID string      `json:"clientOrderId"`
	ExecutedQty   string      `json:"executedQty"`
	CumQuoteQty   string      `json:"cummulativeQuoteQty"`
	Status        string      `json:"status"`
	Fills         []orderFill `json:"fills"`
}

type orderFill struct {
	Price      string `json:"price"`
	Qty        string `json:"qty"`
	Commission string `json:"commission"`
}

func (r *orderResponse) toResult() (*OrderResult, error) {
	filledQty, err := strconv.ParseFloat(r.ExecutedQty, 64)
	if err != nil {
		return nil, fmt.Errorf("parse executedQty %q: %w", r.ExecutedQty, err)
	}

	cumQuoteQty, err := strconv.ParseFloat(r.CumQuoteQty, 64)
	if err != nil {
		return nil, fmt.Errorf("parse cummulativeQuoteQty %q: %w", r.CumQuoteQty, err)
	}

	var avgPrice float64
	if filledQty > 0 {
		avgPrice = cumQuoteQty / filledQty
	}

	var totalFee float64
	for _, f := range r.Fills {
		fee, err := strconv.ParseFloat(f.Commission, 64)
		if err != nil {
			return nil, fmt.Errorf("parse fill commission %q: %w", f.Commission, err)
		}
		totalFee += fee
	}

	return &OrderResult{
		OrderID:       r.OrderID,
		ClientOrderID: r.ClientOrderID,
		FilledQty:     filledQty,
		FilledPrice:   avgPrice,
		Fee:           totalFee,
		Status:        r.Status,
	}, nil
}

type accountResponse struct {
	Balances []accountBalance `json:"balances"`
}

type accountBalance struct {
	Asset  string `json:"asset"`
	Free   string `json:"free"`
	Locked string `json:"locked"`
}

// --- Error handling ---

type apiError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func parseAPIError(body []byte, statusCode int) error {
	var ae apiError
	if err := json.Unmarshal(body, &ae); err == nil && ae.Msg != "" {
		return fmt.Errorf("binance API error %d (HTTP %d): %s", ae.Code, statusCode, ae.Msg)
	}
	return fmt.Errorf("binance API HTTP %d: %s", statusCode, string(body))
}
