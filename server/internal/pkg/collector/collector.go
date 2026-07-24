package collector

import (
	"log"
	"time"

	"slurm-web/server/internal/config"
	"slurm-web/server/internal/model"
	"slurm-web/server/internal/pkg/slurm"
	dbpkg "slurm-web/server/internal/repository"
)

func StartCollector(cfg *config.Config) {
	sc := slurm.NewClient(cfg.Slurm.BinPath)
	interval := time.Duration(cfg.Collector.Interval) * time.Second

	go func() {
		time.Sleep(10 * time.Second) // Wait for server to start
		collect(sc)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			collect(sc)
		}
	}()
}

func collect(sc *slurm.Client) {
	ov, err := sc.GetClusterOverview()
	if err != nil {
		log.Printf("Collector: failed to get overview: %v", err)
		return
	}
	running, pending, err := sc.GetJobCounts()
	if err != nil {
		running, pending = 0, 0
	}

	// Save CPU metric
	dbpkg.DB.Create(&model.ResourceHistory{
		MetricType: "cpu",
		Value:      float64(ov.AllocCPU),
		Total:      float64(ov.TotalCPU),
		NodeCount:  ov.TotalNodes,
		JobRunning: running,
		JobPending: pending,
	})

	// Save Memory metric
	dbpkg.DB.Create(&model.ResourceHistory{
		MetricType: "memory",
		Value:      float64(ov.AllocMemMB),
		Total:      float64(ov.TotalMemMB),
		NodeCount:  ov.TotalNodes,
		JobRunning: running,
		JobPending: pending,
	})

	// Save GPU metric
	if ov.TotalGPU > 0 {
		dbpkg.DB.Create(&model.ResourceHistory{
			MetricType: "gpu",
			Value:      float64(ov.AllocGPU),
			Total:      float64(ov.TotalGPU),
			NodeCount:  ov.TotalNodes,
			JobRunning: running,
			JobPending: pending,
		})
	}
	log.Printf("Collector: metrics saved (running=%d, pending=%d)", running, pending)
}
