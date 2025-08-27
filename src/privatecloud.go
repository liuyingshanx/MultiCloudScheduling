package src

import (
	"errors"
	"fmt"
	"sync"
)

// 私有云实现
type PrivateCloud struct {
	info            Cloud
	sandboxStatuses map[string]SandboxStatus
	mu              sync.Mutex
}

func NewPrivateCloud() *PrivateCloud {
	return &PrivateCloud{
		info: Cloud{
			ID:   "private-1",
			Type: "private",
			AvailableRes: map[string]Quantity{
				"cpu":    50.0,
				"memory": 200.0,
				"gpu":    10.0,
			},
			TotalRes: map[string]Quantity{
				"cpu":    100.0,
				"memory": 500.0,
				"gpu":    20.0,
			},
			Features: []string{"QAT", "GPU", "AMX512"},
			Latency:  10,
			CostRates: map[string]float64{
				"cpu":    0.03,
				"memory": 0.005,
				"gpu":    2.0,
			},
			Status: "available",
		},
		sandboxStatuses: make(map[string]SandboxStatus),
	}
}

func (p *PrivateCloud) GetCloudInfo() Cloud {
	return p.info
}

func (p *PrivateCloud) CanHost(wl Workload) bool {
	// 检查资源是否满足
	for res, req := range wl.Resources {
		if p.info.AvailableRes[res] < req {
			return false
		}
	}
	// 检查所需特性
	for _, feat := range wl.RequiredFeatures {
		if !contains(p.info.Features, feat) {
			return false
		}
	}
	return true
}

func (p *PrivateCloud) CalculateCost(wl Workload) float64 {
	cost := 0.0
	for res, qty := range wl.Resources {
		cost += float64(qty) * p.info.CostRates[res]
	}
	return cost
}

func (p *PrivateCloud) DeployWorkload(wl Workload) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.CanHost(wl) {
		return "", errors.New("资源不足或特性不支持")
	}

	// 扣减资源
	for res, req := range wl.Resources {
		p.info.AvailableRes[res] -= req
	}

	sandboxID := fmt.Sprintf("private-sandbox-%s", wl.ID)
	p.sandboxStatuses[sandboxID] = SandboxRunning
	return sandboxID, nil
}

func (p *PrivateCloud) StopWorkload(sandboxID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	_, exists := p.sandboxStatuses[sandboxID]
	if !exists {
		return errors.New("沙箱不存在")
	}

	// 释放资源（简化实现）
	delete(p.sandboxStatuses, sandboxID)
	return nil
}

func (p *PrivateCloud) GetSandboxStatus(sandboxID string) (SandboxStatus, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	status, exists := p.sandboxStatuses[sandboxID]
	if !exists {
		return "", errors.New("沙箱不存在")
	}
	return status, nil
}

// 模拟沙箱故障（测试用）
func (p *PrivateCloud) SimulateSandboxFailure(sandboxID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, exists := p.sandboxStatuses[sandboxID]; exists {
		p.sandboxStatuses[sandboxID] = SandboxError
	}
}
