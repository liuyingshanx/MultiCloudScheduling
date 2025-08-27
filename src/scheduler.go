package src

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// 已部署工作负载跟踪
type DeployedWorkload struct {
	Workload  Workload
	CloudID   string
	SandboxID string
}

// 调度器结构体
type Scheduler struct {
	clouds              []CloudInterface
	deployedWorkloads   map[string]DeployedWorkload // 工作负载ID -> 部署信息
	mu                  sync.Mutex
	healthCheckTicker   *time.Ticker
	healthCheckInterval time.Duration
}

// 创建新调度器
func NewScheduler(clouds []CloudInterface, healthCheckInterval time.Duration) *Scheduler {
	return &Scheduler{
		clouds:              clouds,
		deployedWorkloads:   make(map[string]DeployedWorkload),
		healthCheckInterval: healthCheckInterval,
	}
}

// 启动健康检查
func (s *Scheduler) StartHealthCheck() {
	s.healthCheckTicker = time.NewTicker(s.healthCheckInterval)
	go func() {
		for range s.healthCheckTicker.C {
			s.performHealthCheck()
		}
	}()
}

// 停止健康检查
func (s *Scheduler) StopHealthCheck() {
	if s.healthCheckTicker != nil {
		s.healthCheckTicker.Stop()
	}
}

// 执行健康检查
func (s *Scheduler) performHealthCheck() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for wlID, dw := range s.deployedWorkloads {
		cloud := s.getCloudByID(dw.CloudID)
		if cloud == nil {
			continue
		}

		status, err := cloud.GetSandboxStatus(dw.SandboxID)
		if err != nil || status != SandboxRunning {
			s.handleFailedWorkload(wlID, dw, cloud)
		}
	}
}

// 处理故障工作负载
func (s *Scheduler) handleFailedWorkload(wlID string, dw DeployedWorkload, cloud CloudInterface) {
	// 停止故障沙箱
	if err := cloud.StopWorkload(dw.SandboxID); err != nil {
		fmt.Printf("停止沙箱 %s 失败: %v\n", dw.SandboxID, err)
	} else {
		fmt.Printf("工作负载 %s 的沙箱 %s 状态异常，已停止\n", wlID, dw.SandboxID)
	}

	// 移除记录并重新调度
	delete(s.deployedWorkloads, wlID)
	newCloudID, err := s.ScheduleByPrice(dw.Workload)
	if err != nil {
		fmt.Printf("工作负载 %s 重新调度失败: %v\n", wlID, err)
		return
	}

	newCloud := s.getCloudByID(newCloudID)
	if newCloud == nil {
		fmt.Printf("找不到目标云环境 %s\n", newCloudID)
		return
	}

	newSandboxID, err := newCloud.DeployWorkload(dw.Workload)
	if err != nil {
		fmt.Printf("工作负载 %s 重新部署失败: %v\n", wlID, err)
		return
	}

	s.deployedWorkloads[wlID] = DeployedWorkload{
		Workload:  dw.Workload,
		CloudID:   newCloudID,
		SandboxID: newSandboxID,
	}
	fmt.Printf("工作负载 %s 已重新调度到 %s，新沙箱ID: %s\n", wlID, newCloudID, newSandboxID)
}

// 部署工作负载
func (s *Scheduler) Deploy(wl Workload) (string, error) {
	cloudID, err := s.ScheduleByPrice(wl)
	if err != nil {
		return "", err
	}

	cloud := s.getCloudByID(cloudID)
	if cloud == nil {
		return "", errors.New("目标云环境不存在")
	}

	sandboxID, err := cloud.DeployWorkload(wl)
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	s.deployedWorkloads[wl.ID] = DeployedWorkload{
		Workload:  wl,
		CloudID:   cloudID,
		SandboxID: sandboxID,
	}
	s.mu.Unlock()

	return sandboxID, nil
}

// 价格最优调度算法
func (s *Scheduler) ScheduleByPrice(wl Workload) (string, error) {
	candidates := make([]struct {
		cloudID string
		cost    float64
	}, 0)

	for _, cloud := range s.clouds {
		info := cloud.GetCloudInfo()
		// 基础过滤
		if !cloud.CanHost(wl) || info.Status != "available" {
			continue
		}
		// 亲和性过滤
		if len(wl.Affinity) > 0 && !contains(wl.Affinity, info.ID) {
			continue
		}
		if len(wl.AntiAffinity) > 0 && contains(wl.AntiAffinity, info.ID) {
			continue
		}
		// 安全级别过滤
		if wl.SecurityLevel == "confidential" && info.Type != "private" {
			continue
		}
		// 延迟敏感过滤
		if wl.LatencySensitive && info.Latency > 30 { // 假设30ms为阈值
			continue
		}

		// 成本计算与过滤
		cost := cloud.CalculateCost(wl)
		if wl.CostLimit > 0 && cost > wl.CostLimit {
			continue
		}

		candidates = append(candidates, struct {
			cloudID string
			cost    float64
		}{info.ID, cost})
	}

	if len(candidates) == 0 {
		return "", errors.New("没有符合条件的云环境")
	}

	// 按成本排序
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].cost < candidates[j].cost
	})

	return candidates[0].cloudID, nil
}

// 均衡调度算法（LeastAllocated）
func (s *Scheduler) ScheduleByBalance(wl Workload) (string, error) {
	candidates := make([]struct {
		cloudID string
		load    float64 // 负载率（0-1）
	}, 0)

	for _, cloud := range s.clouds {
		info := cloud.GetCloudInfo()
		if !cloud.CanHost(wl) || info.Status != "available" {
			continue
		}

		// 计算平均负载率
		totalLoad := 0.0
		resCount := 0
		for res, total := range info.TotalRes {
			if total > 0 {
				used := total - info.AvailableRes[res]
				totalLoad += float64(used / total)
				resCount++
			}
		}
		avgLoad := totalLoad / float64(resCount)

		candidates = append(candidates, struct {
			cloudID string
			load    float64
		}{info.ID, avgLoad})
	}

	if len(candidates) == 0 {
		return "", errors.New("没有符合条件的云环境")
	}

	// 按负载率升序排序（选择负载最低的）
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].load < candidates[j].load
	})

	return candidates[0].cloudID, nil
}

// 辅助函数：检查切片是否包含元素
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// 通过ID获取云环境
func (s *Scheduler) getCloudByID(cloudID string) CloudInterface {
	for _, cloud := range s.clouds {
		if cloud.GetCloudInfo().ID == cloudID {
			return cloud
		}
	}
	return nil
}
