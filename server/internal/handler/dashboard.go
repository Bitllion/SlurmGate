package handler

import (
	"slurm-web/server/internal/pkg/response"
	"slurm-web/server/internal/pkg/slurm"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	slurmClient *slurm.Client
}

func NewDashboardHandler(sc *slurm.Client) *DashboardHandler {
	return &DashboardHandler{slurmClient: sc}
}

// GetOverview returns cluster overview
func (h *DashboardHandler) GetOverview(c *gin.Context) {
	ov, err := h.slurmClient.GetClusterOverview()
	if err != nil {
		response.InternalError(c, "failed to get cluster info: "+err.Error())
		return
	}
	running, pending, err := h.slurmClient.GetJobCounts()
	if err != nil {
		running, pending = 0, 0
	}
	cpuPercent := 0.0
	if ov.TotalCPU > 0 {
		cpuPercent = float64(ov.AllocCPU) / float64(ov.TotalCPU) * 100
	}
	memPercent := 0.0
	if ov.TotalMemMB > 0 {
		memPercent = float64(ov.AllocMemMB) / float64(ov.TotalMemMB) * 100
	}
	gpuPercent := 0.0
	if ov.TotalGPU > 0 {
		gpuPercent = float64(ov.AllocGPU) / float64(ov.TotalGPU) * 100
	}
	// Alert conditions
	alerts := []map[string]interface{}{}
	if ov.DownNodes > 0 {
		alerts = append(alerts, map[string]interface{}{
			"level":   "danger",
			"message": "There are nodes in DOWN state",
		})
	}
	if cpuPercent > 90 {
		alerts = append(alerts, map[string]interface{}{
			"level":   "warning",
			"message": "CPU usage exceeds 90%",
		})
	}
	if memPercent > 90 {
		alerts = append(alerts, map[string]interface{}{
			"level":   "warning",
			"message": "Memory usage exceeds 90%",
		})
	}

	response.Success(c, gin.H{
		"total_nodes":  ov.TotalNodes,
		"idle_nodes":   ov.IdleNodes,
		"alloc_nodes":  ov.AllocNodes,
		"down_nodes":   ov.DownNodes,
		"total_cpu":    ov.TotalCPU,
		"alloc_cpu":    ov.AllocCPU,
		"total_mem_mb": ov.TotalMemMB,
		"alloc_mem_mb": ov.AllocMemMB,
		"total_gpu":    ov.TotalGPU,
		"alloc_gpu":    ov.AllocGPU,
		"cpu_percent":  cpuPercent,
		"mem_percent":  memPercent,
		"gpu_percent":  gpuPercent,
		"job_running":  running,
		"job_pending":  pending,
		"alerts":       alerts,
	})
}

// GetNodes returns node list with optional filters
func (h *DashboardHandler) GetNodes(c *gin.Context) {
	nodes, err := h.slurmClient.ListNodes()
	if err != nil {
		response.InternalError(c, "failed to get nodes: "+err.Error())
		return
	}
	partition := c.Query("partition")
	state := c.Query("state")
	search := c.Query("search")

	filtered := make([]slurm.Node, 0)
	for _, n := range nodes {
		if partition != "" && n.Partitions != partition {
			// Check if node belongs to partition (partitions field may contain multiple)
			if !containsField(n.Partitions, partition) {
				continue
			}
		}
		if state != "" && n.State != state {
			continue
		}
		if search != "" && !containsField(n.Name, search) {
			continue
		}
		// Calculate CPU/mem usage percentage
		if n.CPUTotal > 0 {
			n.CPUUsage = float64(n.CPUAlloc) / float64(n.CPUTotal) * 100
		}
		if n.MemTotalMB > 0 {
			n.MemUsage = float64(n.MemAllocMB) / float64(n.MemTotalMB) * 100
		}
		filtered = append(filtered, n)
	}
	response.Success(c, filtered)
}

// GetNodeDetail returns single node detail
func (h *DashboardHandler) GetNodeDetail(c *gin.Context) {
	name := c.Param("name")
	detail, err := h.slurmClient.GetNodeDetail(name)
	if err != nil {
		response.InternalError(c, "failed to get node detail: "+err.Error())
		return
	}
	response.Success(c, detail)
}

// GetPartitions returns partition list
func (h *DashboardHandler) GetPartitions(c *gin.Context) {
	parts, err := h.slurmClient.ListPartitions()
	if err != nil {
		response.InternalError(c, "failed to get partitions: "+err.Error())
		return
	}
	response.Success(c, parts)
}

// GetTrends returns historical resource data
func (h *DashboardHandler) GetTrends(c *gin.Context) {
	// Placeholder: return current empty data, actual trends come from collector
	response.Success(c, gin.H{
		"cpu_trend":  []map[string]interface{}{},
		"mem_trend":  []map[string]interface{}{},
		"job_trend":  []map[string]interface{}{},
	})
}

func containsField(s, substr string) bool {
	return len(s) >= len(substr) && searchStr(s, substr)
}
func searchStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
