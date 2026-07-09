package domain

import "time"

type Payment struct {
	id                         string `json : id`
	merchant_id                string
	customer_id                string
	order_id                   string
	updated_at                 string
	provider                   string // will change to a custom type
	created_at                 time.Time
	amount                     int
	currency                   string
	status                     string
	provider_session_id        string
	provider_payment_intent_id string
}
