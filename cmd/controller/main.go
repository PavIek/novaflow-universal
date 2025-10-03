package main

import (
	"context"
	"log"

	"github.com/novaflow/novaflow-universal/pkg/client"
)

func main() {
	client := client.MustClient()
	defer client.Close()

	healthy, _ := client.HealthCheck(context.Background())
	if healthy {
		log.Println("✅ NovaFlow 服务运行正常!")
	}
}
