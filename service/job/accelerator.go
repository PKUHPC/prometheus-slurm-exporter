package job

import (
	"bufio"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/log"
	"os/exec"
	"strconv"
	"strings"
)

type AcceleratorMetrics struct {
	Info *prometheus.Desc
}

func NewAcceleratorCollector() *AcceleratorMetrics {
	return &AcceleratorMetrics{
		Info: prometheus.NewDesc(
			"slurm_job_accelerator_info",
			"Accelerator Info",
			[]string{"job_name", "creator", "UUID"},
			nil,
		),
	}
}

// Send all metric descriptions

func (gm *AcceleratorMetrics) Describe(ch chan<- *prometheus.Desc) {
	ch <- gm.Info
}

func (gm *AcceleratorMetrics) Collect(ch chan<- prometheus.Metric) {
	gpuInfo := GetNvidiaInfo()
	log.Infof("gpuInfo: %v", gpuInfo)
	if gpuInfo == nil {
		ch <- prometheus.MustNewConstMetric(
			gm.Info,
			prometheus.GaugeValue,
			0,
			"",
			"",
			"",
		)
		return
	}
	for k, v := range gpuInfo {
		jobInfo := GetJobInfoByPid(k)
		if jobInfo == nil {
			continue
		}
		gpu, _ := strconv.ParseFloat(jobInfo.GPU, 64)
		ch <- prometheus.MustNewConstMetric(
			gm.Info,
			prometheus.GaugeValue,
			gpu,
			jobInfo.JobName,
			jobInfo.User,
			v,
		)
	}
}

func GetNvidiaInfo() (pidToGpu map[string]string) {
	cmd := exec.Command("nvidia-smi", "--query-compute-apps=pid,gpu_uuid", "--format=csv,noheader")
	output, err := cmd.Output()
	if err != nil || len(output) == 0 {
		log.Errorf("get nvidia pid failed: %s\n", err)
		return nil
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	pidToGpu = make(map[string]string)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		parts := strings.Split(line, ", ")
		if len(parts) == 2 {
			pidToGpu[parts[0]] = parts[1]
		}
	}
	return pidToGpu
}

func GetJobInfoByPid(pid string) (jobInfo *SlurmJobInfo) {
	if SlurmJobCache == nil {
		log.Errorf("cache is nil\n")
		return nil
	}
	//log.Infof("SlurmJobCache: %v", SlurmJobCache)
	for _, v := range SlurmJobCache.Items() {
		//log.Infof("cache: %v", v.Object.(*SlurmJobInfo).Pids)
		for _, p := range v.Object.(*SlurmJobInfo).Pids {
			if p != pid {
				continue
			}
			jobInfo = v.Object.(*SlurmJobInfo)
		}
	}
	return jobInfo
}
