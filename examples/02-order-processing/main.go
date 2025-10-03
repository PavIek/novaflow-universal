package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/novaflow/novaflow-universal/pkg/client"
)

type Order struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	client := client.MustClient()
	defer client.Close()

	order := Order{
		ID:        "order_123",
		UserID:    "user_456",
		Amount:    99.99,
		CreatedAt: time.Now(),
	}

	orderData, err := json.Marshal(order)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("📦 发送订单: %s", order.ID)

	log.Printf("✅ 订单处理管道就绪")
	log.Printf("订单数据: %s", string(orderData))
}
