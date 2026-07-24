package slurm

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type Client struct {
	BinPath string
}

func NewClient(binPath string) *Client {
	return &Client{BinPath: binPath}
}

func (c *Client) execCmd(name string, args ...string) (string, error) {
	cmd := exec.Command(c.BinPath+"/"+name, args...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Partition info
type Partition struct {
	Name       string `json:"name"`
	Avail      string `json:"avail"`
	TimeLimit  string `json:"timelimit"`
	Nodes      int    `json:"nodes"`
	State      string `json:"state"`
	NodeList   string `json:"nodelist"`
	MaxJobTime string `json:"max_job_time"`
	DefaultMem string `json:"default_mem"`
}

// Parse sinfo output into partitions
func (c *Client) ListPartitions() ([]Partition, error) {
	out, err := c.execCmd("sinfo", "-h", "-o", "%P|%a|%l|%D|%t|%N")
	if err != nil {
		return nil, err
	}
	var parts []Partition
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) < 6 {
			continue
		}
		nodes, _ := strconv.Atoi(strings.TrimSpace(fields[3]))
		parts = append(parts, Partition{
			Name:      strings.TrimSpace(fields[0]),
			Avail:     strings.TrimSpace(fields[1]),
			TimeLimit: strings.TrimSpace(fields[2]),
			Nodes:     nodes,
			State:     strings.TrimSpace(fields[4]),
			NodeList:  strings.TrimSpace(fields[5]),
		})
	}
	return parts, nil
}

// Node info
type Node struct {
	Name        string  `json:"name"`
	State       string  `json:"state"`
	CPUAlloc    int     `json:"cpu_alloc"`
	CPUTotal    int     `json:"cpu_total"`
	CPUUsage    float64 `json:"cpu_usage"`    // percentage
	MemAllocMB  int     `json:"mem_alloc_mb"`
	MemTotalMB  int     `json:"mem_total_mb"`
	MemUsage    float64 `json:"mem_usage"`    // percentage
	GPUAlloc    int     `json:"gpu_alloc"`
	GPUTotal    int     `json:"gpu_total"`
	Load        float64 `json:"load"`
	RunningJobs int     `json:"running_jobs"`
	Partitions  string  `json:"partitions"`
}

func (c *Client) ListNodes() ([]Node, error) {
	out, err := c.execCmd("sinfo", "-h", "-N", "-o", "%n|%t|%c|%m|%G|%O|%P")
	if err != nil {
		return nil, err
	}
	var nodes []Node
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) < 7 {
			continue
		}
		node := Node{
			Name:       strings.TrimSpace(fields[0]),
			State:      strings.TrimSpace(fields[1]),
			Partitions: strings.TrimSpace(fields[6]),
		}
		// CPUs
		cpuStr := strings.TrimSpace(fields[2])
		if n, err := strconv.Atoi(cpuStr); err == nil {
			node.CPUTotal = n
		}
		// Memory in MB
		memStr := strings.TrimSpace(fields[3])
		if n, err := strconv.Atoi(memStr); err == nil {
			node.MemTotalMB = n
		}
		// Gres (GPU)
		gresStr := strings.TrimSpace(fields[4])
		if gresStr != "(null)" && gresStr != "" {
			// e.g. "gpu:4" — parse GPU count
			re := regexp.MustCompile(`gpu[:\s]*(\d+)`)
			if m := re.FindStringSubmatch(gresStr); len(m) > 1 {
				if n, err := strconv.Atoi(m[1]); err == nil {
					node.GPUTotal = n
				}
			}
		}
		// Load from field 5
		loadStr := strings.TrimSpace(fields[5])
		if n, err := strconv.ParseFloat(loadStr, 64); err == nil {
			node.Load = n
		}
		nodes = append(nodes, node)
	}
	return nodes, nil
}

// NodeDetail from scontrol
type NodeDetail struct {
	Node
	Arch      string `json:"arch"`
	OS        string `json:"os"`
	Comment   string `json:"comment"`
	Reason    string `json:"reason"`
	Addr      string `json:"addr"`
	HostName  string `json:"hostname"`
	FreeMemMB int    `json:"free_mem_mb"`
}

func (c *Client) GetNodeDetail(nodeName string) (*NodeDetail, error) {
	out, err := c.execCmd("scontrol", "show", "node", nodeName, "-o")
	if err != nil {
		return nil, err
	}
	detail := &NodeDetail{}
	detail.Name = nodeName
	vals := parseKeyValue(out)
	detail.State = vals["State"]
	detail.Arch = vals["Arch"]
	detail.OS = vals["OS"]
	detail.Addr = vals["NodeAddr"]
	detail.HostName = vals["NodeHostName"]
	detail.Comment = vals["Comment"]
	detail.Reason = vals["Reason"]
	if v, err := strconv.Atoi(vals["CPUTot"]); err == nil {
		detail.CPUTotal = v
	}
	if v, err := strconv.Atoi(vals["CPUAlloc"]); err == nil {
		detail.CPUAlloc = v
	}
	if v, err := strconv.Atoi(vals["RealMemory"]); err == nil {
		detail.MemTotalMB = v
	}
	if v, err := strconv.Atoi(vals["AllocMem"]); err == nil {
		detail.MemAllocMB = v
	}
	if v, err := strconv.Atoi(vals["FreeMem"]); err == nil {
		detail.FreeMemMB = v
	}
	if detail.CPUTotal > 0 {
		detail.CPUUsage = float64(detail.CPUAlloc) / float64(detail.CPUTotal) * 100
	}
	if detail.MemTotalMB > 0 {
		detail.MemUsage = float64(detail.MemAllocMB) / float64(detail.MemTotalMB) * 100
	}
	return detail, nil
}

// Job info from squeue
type Job struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Partition string `json:"partition"`
	State     string `json:"state"`
	SubmitAt  string `json:"submit_at"`
	RunTime   string `json:"run_time"`
	Nodes     int    `json:"nodes"`
	CPUs      int    `json:"cpus"`
	User      string `json:"user"`
	Reason    string `json:"reason"`
}

// ListJobs: if username is empty, list all (admin); otherwise filter by user
func (c *Client) ListJobs(username string) ([]Job, error) {
	args := []string{"-h", "-o", "%A|%j|%P|%t|%V|%M|%D|%c|%u|%r"}
	if username != "" {
		args = append(args, "-u", username)
	}
	out, err := c.execCmd("squeue", args...)
	if err != nil {
		return nil, err
	}
	var jobs []Job
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) < 10 {
			continue
		}
		nodes, _ := strconv.Atoi(strings.TrimSpace(fields[6]))
		cpus, _ := strconv.Atoi(strings.TrimSpace(fields[7]))
		jobs = append(jobs, Job{
			ID:        strings.TrimSpace(fields[0]),
			Name:      strings.TrimSpace(fields[1]),
			Partition: strings.TrimSpace(fields[2]),
			State:     strings.TrimSpace(fields[3]),
			SubmitAt:  strings.TrimSpace(fields[4]),
			RunTime:   strings.TrimSpace(fields[5]),
			Nodes:     nodes,
			CPUs:      cpus,
			User:      strings.TrimSpace(fields[8]),
			Reason:    strings.TrimSpace(fields[9]),
		})
	}
	return jobs, nil
}

// SubmitJob submits a job script via sbatch
func (c *Client) SubmitJob(scriptPath string) (string, error) {
	out, err := c.execCmd("sbatch", "--parsable", scriptPath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// CancelJob cancels a job by ID
func (c *Client) CancelJob(jobID string) error {
	_, err := c.execCmd("scancel", jobID)
	return err
}

// HoldJob holds a job
func (c *Client) HoldJob(jobID string) error {
	_, err := c.execCmd("scontrol", "hold", jobID)
	return err
}

// ReleaseJob releases a held job
func (c *Client) ReleaseJob(jobID string) error {
	_, err := c.execCmd("scontrol", "release", jobID)
	return err
}

// DrainNode drains a node
func (c *Client) DrainNode(nodeName, reason string) error {
	args := []string{"update", "NodeName=" + nodeName, "State=DOWN", "Reason=" + reason}
	_, err := c.execCmd("scontrol", args...)
	return err
}

// ResumeNode resumes a node
func (c *Client) ResumeNode(nodeName string) error {
	_, err := c.execCmd("scontrol", "update", "NodeName="+nodeName, "State=RESUME")
	return err
}

// ClusterOverview returns count summary
type ClusterOverview struct {
	TotalNodes   int `json:"total_nodes"`
	IdleNodes    int `json:"idle_nodes"`
	AllocNodes   int `json:"alloc_nodes"`
	DownNodes    int `json:"down_nodes"`
	TotalCPU     int `json:"total_cpu"`
	AllocCPU     int `json:"alloc_cpu"`
	TotalMemMB   int `json:"total_mem_mb"`
	AllocMemMB   int `json:"alloc_mem_mb"`
	TotalGPU     int `json:"total_gpu"`
	AllocGPU     int `json:"alloc_gpu"`
}

func (c *Client) GetClusterOverview() (*ClusterOverview, error) {
	nodes, err := c.ListNodes()
	if err != nil {
		return nil, err
	}
	ov := &ClusterOverview{TotalNodes: len(nodes)}
	for _, n := range nodes {
		switch strings.ToLower(n.State) {
		case "idle":
			ov.IdleNodes++
		case "alloc", "mix":
			ov.AllocNodes++
		case "down", "drain", "drained":
			ov.DownNodes++
		}
		ov.TotalCPU += n.CPUTotal
		ov.AllocCPU += n.CPUAlloc
		ov.TotalMemMB += n.MemTotalMB
		ov.AllocMemMB += n.MemAllocMB
		ov.TotalGPU += n.GPUTotal
		ov.AllocGPU += n.GPUAlloc
	}
	return ov, nil
}

// JobCounts returns running & pending job counts
func (c *Client) GetJobCounts() (running, pending int, err error) {
	jobs, err := c.ListJobs("")
	if err != nil {
		return 0, 0, err
	}
	for _, j := range jobs {
		if j.State == "PENDING" {
			pending++
		} else if j.State == "RUNNING" {
			running++
		}
	}
	return
}

// GetJobDetail returns detailed job info from scontrol
func (c *Client) GetJobDetail(jobID string) (map[string]string, error) {
	out, err := c.execCmd("scontrol", "show", "job", jobID, "-o")
	if err != nil {
		return nil, err
	}
	return parseKeyValue(out), nil
}

// parseKeyValue parses scontrol -o key=value output
func parseKeyValue(s string) map[string]string {
	m := make(map[string]string)
	for _, tok := range strings.Fields(s) {
		eq := strings.Index(tok, "=")
		if eq < 0 {
			continue
		}
		key := tok[:eq]
		val := tok[eq+1:]
		m[key] = val
	}
	return m
}
