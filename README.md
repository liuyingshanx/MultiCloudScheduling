# 混合云调度

### 需求分析

设计一个支持混合云部署的沙箱调度系统，满足多云环境下高效调度沙箱资源的需求。 决定将某workload沙箱调度到哪一个云环境，如本地私有云，远程不同的CSP（如 Azure，AWS，阿里云等）。由于各个私有云/公有云内部有自治的调度系统（如基于kubernetes及扩展插件的），所以调度方面，此混合云调度器用来确定将沙箱调度到哪个云环境中运行。

调度决策取决于以下方面：

- [必需]workload的之间的依赖/亲和性/拓扑关系
  
- [必需]workload的资源满足目标云环境需求（基础资源及集群中是否部署特定硬件/feature）
  
- [必需]workload要求的网络延迟敏感程度
  
- [必需]workload在云环境部署的价格成本
  
- [可选]workload在多云上的均衡调度（LeastAllocated）/紧凑调度（MostAllocated）
  
- [可选]workload的保密和安全性（是否需要在私有环境部署）
  
- [可选]任务批调度（Gang scheduling）
  

### 接口设计

包括对不同云环境的抽象（代码以本地私有云和AWS公有云为接口实现为例）。

首先是对云的统一抽象接口：

```go
type CloudInterface interface {
    GetCloudInfo() Cloud                // 获取云环境信息
    CanHost(wl Workload) bool           // 检查是否能承载该任务
    CalculateCost(wl Workload) float64  // 计算任务每小时成本
    DeployWorkload(wl Workload) (string, error) // 部署任务，返回沙箱ID
    StopWorkload(sandboxID string) error       // 停止任务
    GetSandboxStatus(sandboxID string) (SandboxStatus, error)
}
```

```go
type Cloud struct {
    ID            string            // 云环境唯一标识，如"private-1", "aws", "azure"
    Type          string            // 类型："private"/"public"
    AvailableRes  map[string]Quantity // 可用资源，如{"cpu":100.0, "memory":500.0}
    TotalRes      map[string]Quantity // 总资源，用于计算负载
    Features      []string          // 支持的特性
    Latency       int               // 平均延迟(ms)
    CostRates     map[string]float64 // 资源单价（每小时/单位），如{"cpu":0.05, "gpu":3.0}
    Status        string            // 状态："available"/"maintenance"/"down"
}
```

然后是对待调度workload（沙箱）定义：

```go
type Workload struct {
    ID              string            // 任务唯一标识
    Resources       map[string]Quantity // 资源需求，如{"cpu":2.0, "memory":8.0, "gpu":1}
    Dependencies    []string          // 依赖的其他任务ID（批调度用）
    Affinity        []string          // 亲和的云ID列表，如["private-cloud", "aws"]
    AntiAffinity    []string          // 反亲和的云ID列表，如["azure"]
    LatencySensitive bool             // 是否延迟敏感
    SecurityLevel   string            // 安全级别："public/confidential"
    CostLimit       float64           // 每小时最大可接受成本（0表示无限制）
    RequiredFeatures []string         // 所需特性，如["QAT", "AMX512"]
}
```

### 代码实现


**调度算法设计**

调度器主题是一个FIFO的workqueue，queue里面的元素是待调度的沙箱对象。

在列出的可以做trade off的要素中，选择实现了两种调度算法：

- 基于价格最优的调度
  
- 均衡调度（LeastAllocated）

**多云适配**

模拟本地私有云和AWS两种云环境的差异处理

**监控与容错**

调度器定期做sandbox的healthcheck，如果状态有问题，触发Destroy方法并重新调度。

### 运行方式

go run cmd/main.go