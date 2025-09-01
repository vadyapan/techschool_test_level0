package domain

import (
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit"
)

type Delivery struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Zip     string `json:"zip"`
	City    string `json:"city"`
	Address string `json:"address"`
	Region  string `json:"region"`
	Email   string `json:"email"`
}

type Payment struct {
	Transaction  string `json:"transaction"`
	RequestID    string `json:"request_id"`
	Currency     string `json:"currency"`
	Provider     string `json:"provider"`
	Amount       int    `json:"amount"`
	PaymentDT    uint64 `json:"payment_dt"`
	Bank         string `json:"bank"`
	DeliveryCost uint8  `json:"delivery_cost"`
	GoodsTotal   uint16 `json:"goods_total"`
	CustomFee    uint8  `json:"custom_fee"`
}

type Item struct {
	ChrtID      int    `json:"chrt_id"`
	TrackNumber string `json:"track_number"`
	Price       int    `json:"price"`
	Rid         string `json:"rid"`
	Name        string `json:"name"`
	Sale        int    `json:"sale"`
	Size        string `json:"size"`
	TotalPrice  int    `json:"total_price"`
	NmID        int    `json:"nm_id"`
	Brand       string `json:"brand"`
	Status      int    `json:"status"`
}

type Order struct {
	OrderUID        string    `json:"order_uid"`
	TrackNumber     string    `json:"track_number"`
	Entry           string    `json:"entry"`
	Delivery        Delivery  `json:"delivery"`
	Payment         Payment   `json:"payment"`
	Items           []Item    `json:"items"`
	Locale          string    `json:"locale"`
	InternalSign    string    `json:"internal_signature"`
	CustomerID      string    `json:"customer_id"`
	DeliveryService string    `json:"delivery_service"`
	ShardKey        string    `json:"shardkey"`
	SmID            uint8     `json:"sm_id"`
	DateCreated     time.Time `json:"date_created"`
	OofShard        string    `json:"oof_shard"`
}

func NewOrder() Order {
	gofakeit.Seed(time.Now().UnixNano())
	UUID := gofakeit.UUID()
	trackNumber := strings.ToUpper(gofakeit.Company())

	return Order{
		OrderUID:    UUID,
		TrackNumber: trackNumber,
		Entry:       strings.ToUpper(gofakeit.CompanySuffix()),
		Delivery: Delivery{
			Name:    gofakeit.Name(),
			Phone:   gofakeit.Phone(),
			Zip:     gofakeit.Zip(),
			City:    gofakeit.City(),
			Address: gofakeit.Address().Address,
			Region:  gofakeit.State(),
			Email:   gofakeit.Email(),
		},
		Payment: Payment{
			Transaction:  UUID,
			RequestID:    "",
			Currency:     gofakeit.Currency().Short,
			Provider:     strings.ToLower(gofakeit.Company()),
			Amount:       gofakeit.Number(10, 99999999),
			PaymentDT:    gofakeit.Uint64(),
			Bank:         strings.ToLower(gofakeit.Company()),
			DeliveryCost: gofakeit.Uint8(),
			GoodsTotal:   gofakeit.Uint16(),
			CustomFee:    gofakeit.Uint8(),
		},
		Items:           generateItems(trackNumber),
		Locale:          "en",
		InternalSign:    "",
		CustomerID:      gofakeit.Username(),
		DeliveryService: "meest",
		ShardKey:        strconv.Itoa(int(gofakeit.Uint8())),
		SmID:            gofakeit.Uint8(),
		DateCreated:     gofakeit.Date(),
		OofShard:        strconv.Itoa(int(gofakeit.Uint8())),
	}
}

func generateItems(trackNumber string) []Item {
	gofakeit.Seed(time.Now().UnixNano())
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	countItems := r.Intn(5) + 1

	items := make([]Item, countItems)

	for i := 0; i < countItems; i++ {
		items[i] = Item{
			ChrtID:      gofakeit.Number(100000, 999999),
			TrackNumber: trackNumber,
			Price:       gofakeit.Number(100, 1000),
			Rid:         gofakeit.UUID(),
			Name:        gofakeit.BeerName(),
			Sale:        gofakeit.Number(0, 50),
			Size:        gofakeit.RandString([]string{"S", "M", "L", "XL"}),
			TotalPrice:  gofakeit.Number(100, 2000),
			NmID:        gofakeit.Number(100000, 999999),
			Brand:       gofakeit.Company(),
			Status:      gofakeit.Number(100, 300),
		}
	}

	return items
}
