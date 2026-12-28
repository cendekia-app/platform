// Package collectiontest is a local provider for synthetic school fixtures.
// Its merchants, orders and signing material exist only for the life of a test.
package collectiontest

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

var errInvalid = errors.New("unrecognised trial payment")

type Client struct {
	mu        sync.RWMutex
	secret    [32]byte
	schools   map[value.ID]finance.CollectionMerchant
	merchants map[value.ID]finance.CollectionMerchant
	orders    map[value.ID]finance.GatewayOrder
	reports   map[reportKey]finance.ProviderReport
}

var _ finance.PaymentGateway = (*Client)(nil)

func New() *Client {
	c := &Client{schools: make(map[value.ID]finance.CollectionMerchant), merchants: make(map[value.ID]finance.CollectionMerchant), orders: make(map[value.ID]finance.GatewayOrder)}
	rand.Read(c.secret[:])
	return c
}

// Register binds instructions to the synthetic school's own bank.
func (c *Client) Register(unit, foundation, bank value.ID) finance.CollectionMerchant {
	c.mu.Lock()
	defer c.mu.Unlock()
	m := finance.CollectionMerchant{ID: value.NewID(), Unit: unit, Foundation: foundation, Bank: bank, Name: "Sekolah Uji Coba", Lifetime: time.Hour}
	c.schools[unit] = m
	c.merchants[m.ID] = m
	return m
}

func (c *Client) Merchant(unit value.ID) (finance.CollectionMerchant, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	m, ok := c.schools[unit]
	return m, ok
}

func (c *Client) Issue(_ context.Context, order finance.GatewayOrder) (finance.Instrument, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.merchants[order.Binding]; !ok || order.ID == (value.ID{}) || order.Amount < 1 || order.Amount > 100000000 || order.ExpiresAt.IsZero() || (order.Channel != "va" && order.Channel != "qris") {
		return finance.Instrument{}, errInvalid
	}
	order.ExpiresAt = order.ExpiresAt.UTC()
	if first, ok := c.orders[order.ID]; ok && first != order {
		return finance.Instrument{}, errInvalid
	}
	c.orders[order.ID] = order
	if order.Channel == "va" {
		return finance.Instrument{Account: "UJI-" + hex.EncodeToString(order.ID[:])}, nil
	}
	code, err := finance.TrialSymbol(order.ID)
	return finance.Instrument{QRCode: code}, err
}

type notice struct {
	Binding, Order, Event, Payment value.ID
	Amount, Quoted                 value.Rupiah
	Channel, Currency, Status      string
	PaidAt                         time.Time
}

func (c *Client) mac(stamp string, raw []byte) []byte {
	mac := hmac.New(sha256.New, c.secret[:])
	mac.Write([]byte(stamp + "."))
	mac.Write(raw)
	return mac.Sum(nil)
}

// Credit lets a test drive the provider side independently of the browser.
// Delivery time can change on retry. Payment time is a fact about the credit.
func (c *Client) Credit(id, event, payment value.ID, amount value.Rupiah, paidAt, now time.Time) (value.ID, []byte, string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	order, ok := c.orders[id]
	if !ok {
		return value.ID{}, nil, "", errInvalid
	}
	body, err := json.Marshal(notice{Binding: order.Binding, Order: id, Event: event, Payment: payment, Amount: amount, Quoted: order.Amount, Channel: order.Channel, Currency: "IDR", Status: "paid", PaidAt: paidAt.UTC()})
	if err != nil {
		return value.ID{}, nil, "", fmt.Errorf("encode provider event: %w", err)
	}
	stamp := strconv.FormatInt(now.Unix(), 10)
	return order.Binding, body, stamp + "." + hex.EncodeToString(c.mac(stamp, body)), nil
}

func (c *Client) Verify(binding value.ID, raw []byte, signature string, now time.Time) (finance.ProviderCredit, error) {
	stamp, sig, _ := strings.Cut(signature, ".")
	seconds, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil || len(sig) != sha256.Size*2 || len(raw) > 8192 || seconds < now.Unix()-300 || seconds > now.Unix()+300 {
		return finance.ProviderCredit{}, errInvalid
	}
	received, err := hex.DecodeString(sig)
	if err != nil || !hmac.Equal(received, c.mac(stamp, raw)) {
		return finance.ProviderCredit{}, errInvalid
	}
	var n notice
	if json.Unmarshal(raw, &n) != nil || n.invalid(binding, now) {
		return finance.ProviderCredit{}, errInvalid
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	order, ok := c.orders[n.Order]
	if !ok || order.Binding != binding || order.Amount != n.Quoted || order.Channel != n.Channel {
		return finance.ProviderCredit{}, errInvalid
	}
	return finance.ProviderCredit{Merchant: c.merchants[binding], Event: n.Event, Payment: n.Payment, Order: n.Order, Amount: n.Amount, Quoted: n.Quoted, Channel: n.Channel, PaidAt: n.PaidAt}, nil
}

func (n notice) invalid(binding value.ID, now time.Time) bool {
	return n.Binding != binding || n.Currency != "IDR" || n.Status != "paid" || n.Amount < 1 || n.Amount > 100000000 || n.PaidAt.IsZero() || n.PaidAt.After(now) || n.Payment == (value.ID{}) || n.Event == (value.ID{})
}

type reportKey struct {
	binding value.ID
	day     value.Date
}

// Publish supplies the trial merchant's reporting channel. No staff API can submit a report.
func (c *Client) Publish(r finance.ProviderReport) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	m, ok := c.merchants[r.Binding]
	if !ok || r.Bank != m.Bank || r.Day.IsZero() {
		return errInvalid
	}
	if c.reports == nil {
		c.reports = make(map[reportKey]finance.ProviderReport)
	}
	c.reports[reportKey{r.Binding, r.Day}] = r
	return nil
}
func (c *Client) Report(_ context.Context, binding value.ID, day value.Date) (finance.ProviderReport, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	r, ok := c.reports[reportKey{binding, day}]
	if !ok {
		return finance.ProviderReport{}, errInvalid
	}
	return r, nil
}
