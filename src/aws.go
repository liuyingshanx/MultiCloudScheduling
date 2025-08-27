package src

import (
	"errors"
	"fmt"
	"sync"
)

// AWS云实现
type AWSCloud struct {
	info            Cloud
	sandboxStatuses map[string]SandboxStatus
	mu              sync.Mutex
}

func NewAWSCloud() *AWSCloud {
	return &AWSCloud{
		info: Cloud{
			ID:   "aws-1",
			Type: "public",
			AvailableRes: map[string]Quantity{
				"cpu":    100.0,
				"memory": 500.0,
				"gpu":    20.0,
			},
			TotalRes: map[string]Quantity{
				"cpu":    200.0,
				"memory": 1000.0,
				"gpu":    50.0,
			},
			Features: []string{"GPU", "AMX512"},
			Latency:  50,
			CostRates: map[string]float64{
				"cpu":    0.05,
				"memory": 0.01,
				"gpu":    3.0,
			},
			Status: "available",
		},
		sandboxStatuses: make(map[string]SandboxStatus),
	}
}

func (a *AWSCloud) GetCloudInfo() Cloud {
	return a.info
}

func (a *AWSCloud) CanHost(wl Workload) bool {
	// 检查资源是否满足
	for res, req := range wl.Resources {
		if a.info.AvailableRes[res] < req {
			return false
		}
	}
	// 检查所需特性
	for _, feat := range wl.RequiredFeatures {
		if !contains(a.info.Features, feat) {
			return false
		}
	}
	return true
}

func (a *AWSCloud) CalculateCost(wl Workload) float64 {
	cost := 0.0
	for res, qty := range wl.Resources {
		cost += float64(qty) * a.info.CostRates[res]
	}
	return cost
}

func (a *AWSCloud) DeployWorkload(wl Workload) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.CanHost(wl) {
		return "", errors.New("资源不足或特性不支持")
	}

	// 扣减资源
	for res, req := range wl.Resources {
		a.info.AvailableRes[res] -= req
	}

	sandboxID := fmt.Sprintf("aws-sandbox-%s", wl.ID)
	a.sandboxStatuses[sandboxID] = SandboxRunning
	return sandboxID, nil
}

func (a *AWSCloud) StopWorkload(sandboxID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	_, exists := a.sandboxStatuses[sandboxID]
	if !exists {
		return errors.New("沙箱不存在")
	}

	// 释放资源（简化实现）
	delete(a.sandboxStatuses, sandboxID)
	return nil
}

func (a *AWSCloud) GetSandboxStatus(sandboxID string) (SandboxStatus, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	status, exists := a.sandboxStatuses[sandboxID]
	if !exists {
		return "", errors.New("沙箱不存在")
	}
	return status, nil
}

// 模拟沙箱故障（测试用）
func (a *AWSCloud) SimulateSandboxFailure(sandboxID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.sandboxStatuses[sandboxID]; exists {
		a.sandboxStatuses[sandboxID] = SandboxError
	}
}
