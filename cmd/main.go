package main

import (
	"fmt"
	"hybridcloud/src"
	"time"
)

func main() {
	// 初始化云环境
	awsCloud := src.NewAWSCloud()
	privateCloud := src.NewPrivateCloud()

	// 创建调度器（不启用健康检查）
	scheduler := src.NewScheduler([]src.CloudInterface{awsCloud, privateCloud}, time.Second)
	scheduler.StartHealthCheck()
	defer scheduler.StopHealthCheck()
	// 定义测试工作负载
	testWorkloads := []src.Workload{
		{
			ID:               "wl-1",
			Resources:        map[string]src.Quantity{"cpu": 2.0, "memory": 8.0},
			LatencySensitive: true,
			SecurityLevel:    "public",
			CostLimit:        0.5,
			RequiredFeatures: []string{},
		},
		{
			ID:               "wl-2",
			Resources:        map[string]src.Quantity{"cpu": 4.0, "memory": 16.0, "gpu": 1},
			SecurityLevel:    "confidential",
			CostLimit:        2.0,
			RequiredFeatures: []string{"QAT"},
		},
		{
			ID:               "wl-3",
			Resources:        map[string]src.Quantity{"cpu": 8.0, "memory": 32.0},
			LatencySensitive: false,
			SecurityLevel:    "public",
			CostLimit:        0.3,
			Affinity:         []string{"aws-1"}, // 亲和AWS
		},
	}

	// 展示价格最优调度结果
	fmt.Println("=== 价格最优调度结果 ===")
	for _, wl := range testWorkloads {
		cloudID, err := scheduler.ScheduleByPrice(wl)
		if err != nil {
			fmt.Printf("工作负载 %s 调度失败: %v\n", wl.ID, err)
		} else {
			cost := 0.0
			// 计算调度成本
			switch cloudID {
			case "aws-1":
				cost = awsCloud.CalculateCost(wl)
			case "private-1":
				cost = privateCloud.CalculateCost(wl)
			}
			fmt.Printf("工作负载 %s 被调度到 %s，预估成本: $%.2f/小时\n",
				wl.ID, cloudID, cost)
		}
	}

	// 展示均衡调度结果
	fmt.Println("\n=== 均衡负载调度结果 ===")
	for _, wl := range testWorkloads {
		cloudID, err := scheduler.ScheduleByBalance(wl)
		if err != nil {
			fmt.Printf("工作负载 %s 调度失败: %v\n", wl.ID, err)
		} else {
			fmt.Printf("工作负载 %s 被调度到 %s\n", wl.ID, cloudID)
		}
	}
}
