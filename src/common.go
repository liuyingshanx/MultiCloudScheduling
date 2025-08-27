package src

// 资源数量类型
type Quantity float64

// 沙箱状态枚举
type SandboxStatus string

const (
	SandboxRunning SandboxStatus = "running"
	SandboxStopped SandboxStatus = "stopped"
	SandboxError   SandboxStatus = "error"
)

// 云环境接口定义
type CloudInterface interface {
	GetCloudInfo() Cloud
	CanHost(wl Workload) bool
	CalculateCost(wl Workload) float64
	DeployWorkload(wl Workload) (string, error)
	StopWorkload(sandboxID string) error
	GetSandboxStatus(sandboxID string) (SandboxStatus, error)
}

// 云环境信息结构
type Cloud struct {
	ID           string              // 云环境唯一标识
	Type         string              // 类型："private"/"public"
	AvailableRes map[string]Quantity // 可用资源
	TotalRes     map[string]Quantity // 总资源
	Features     []string            // 支持的特性
	Latency      int                 // 平均延迟(ms)
	CostRates    map[string]float64  // 资源单价（每小时/单位）
	Status       string              // 状态："available"/"maintenance"/"down"
}

// 工作负载定义
type Workload struct {
	ID               string              // 任务唯一标识
	Resources        map[string]Quantity // 资源需求
	Dependencies     []string            // 依赖的其他任务ID
	Affinity         []string            // 亲和的云ID列表
	AntiAffinity     []string            // 反亲和的云ID列表
	LatencySensitive bool                // 是否延迟敏感
	SecurityLevel    string              // 安全级别："public/confidential"
	CostLimit        float64             // 每小时最大可接受成本（0表示无限制）
	RequiredFeatures []string            // 所需特性
}
