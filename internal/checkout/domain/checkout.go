package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"strings"
	"time"
)

var ErrInvalidCurrency = errors.New("currency must be a three-letter code")

type Checkout struct {
	ID        string    `json:"id"`
	Currency  string    `json:"currency"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Items     []Item    `json:"items"`
}

type Item struct {
	ID          string `json:"id"`
	ProductID   string `json:"product_id"`
	Description string `json:"description"`
	UnitPrice   int64  `json:"unit_price_minor"`
	Quantity    int    `json:"quantity"`
}

func NewItem(productID, description string, price int64, quantity int) (Item, error) {
	if strings.TrimSpace(productID) == "" || strings.TrimSpace(description) == "" || price < 0 || quantity < 1 || quantity > 1000 {
		return Item{}, errors.New("invalid checkout item")
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return Item{}, err
	}
	id := hex.EncodeToString(b)
	id = id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
	return Item{ID: id, ProductID: productID, Description: description, UnitPrice: price, Quantity: quantity}, nil
}
func (c *Checkout) AddItem(item Item) error {
	if c.Status != "pending" {
		return errors.New("checkout is not editable")
	}
	c.Items = append(c.Items, item)
	return nil
}
func (c Checkout) TotalMinor() int64 {
	var total int64
	for _, i := range c.Items {
		if i.Quantity < 1 || i.UnitPrice < 0 || i.UnitPrice > math.MaxInt64/int64(i.Quantity) {
			return -1
		}
		itemTotal := i.UnitPrice * int64(i.Quantity)
		if total > math.MaxInt64-itemTotal {
			return -1
		}
		total += itemTotal
	}
	return total
}

func (c *Checkout) Validate() error {
	if c.Status != "pending" {
		return errors.New("checkout cannot be validated in current state")
	}
	if len(c.Items) == 0 {
		return errors.New("checkout must contain at least one item")
	}
	if c.TotalMinor() < 0 {
		return errors.New("checkout total exceeds the supported amount")
	}
	c.Status = "validated"
	return nil
}
func (c *Checkout) Confirm() error {
	if c.Status != "validated" {
		return errors.New("checkout must be validated before confirmation")
	}
	c.Status = "processing"
	return nil
}
func (c *Checkout) Cancel() error {
	if c.Status == "completed" || c.Status == "cancelled" || c.Status == "expired" {
		return errors.New("checkout cannot be cancelled in current state")
	}
	c.Status = "cancelled"
	return nil
}

func NewCheckout(currency string) (Checkout, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if len(currency) != 3 || strings.Trim(currency, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return Checkout{}, ErrInvalidCurrency
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return Checkout{}, err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	id := hex.EncodeToString(b)
	id = id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
	return Checkout{ID: id, Currency: currency, Status: "pending", CreatedAt: time.Now().UTC()}, nil
}
