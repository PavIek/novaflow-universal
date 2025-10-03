package main

import (
	"context"
	"log"

	"github.com/novaflow/novaflow-universal/pkg/client"
)

func main() {
	c := client.MustClient()
	defer c.Close()

	healthy, err := c.HealthCheck(context.Background())
	if err != nil {
		log.Fatalf("健康检查失败：%v", err)
	}

	if healthy {
		log.Println("✅ NovaFlow 服务运行正常")
	} else {
		log.Println("❌ NovaFlow 服务异常")
	}

	log.Println("🎉 基础示例运行成功！")
}
