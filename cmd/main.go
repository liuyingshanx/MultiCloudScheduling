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

	// 创建调度器（队列大小为10）
	scheduler := src.NewScheduler(
		[]src.CloudInterface{awsCloud, privateCloud},
		time.Second, // 健康检查时间间隔
		10,          // 队列大小
	)
	defer scheduler.StopQueueProcessor()

	// 启动队列处理器
	scheduler.StartQueueProcessor()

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
		{
			ID:               "wl-4",
			Resources:        map[string]src.Quantity{"cpu": 1.0, "memory": 4.0},
			LatencySensitive: true,
			SecurityLevel:    "public",
			CostLimit:        0.1,
		},
	}

	// 向队列添加工作负载
	fmt.Println("=== 向调度队列添加工作负载 ===")
	for _, wl := range testWorkloads {
		err := scheduler.EnqueueWorkload(wl)
		if err != nil {
			fmt.Printf("工作负载 %s 添加到队列失败: %v\n", wl.ID, err)
		} else {
			fmt.Printf("工作负载 %s 已添加到调度队列，当前队列长度: %d\n",
				wl.ID, scheduler.GetQueueLength())
		}
	}

	// 等待队列处理完成
	fmt.Println("\n=== 等待队列处理完成 ===")
	for scheduler.GetQueueLength() > 0 {
		fmt.Printf("剩余待处理任务: %d，等待中...\n", scheduler.GetQueueLength())
		time.Sleep(1 * time.Second)
	}

	fmt.Println("\n=== 所有任务处理完成 ===")
}
