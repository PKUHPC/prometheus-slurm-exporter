package job

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type CPUMetrics struct {
	usage *prometheus.Desc
	quota *prometheus.Desc
}

func NewCPUsCollector() *CPUMetrics {
	return &CPUMetrics{
		usage: prometheus.NewDesc(
			"slurm_job_cpus_usage_seconds_total",
			"Usage CPUs",
			[]string{"job_name", "creator"},
			nil,
		),
		quota: prometheus.NewDesc(
			"slurm_job_cpus_quota",
			"Quota CPUs",
			[]string{"job_name", "creator"},
			nil,
		),
	}
}

// Send all metric descriptions

func (jc *CPUMetrics) Describe(ch chan<- *prometheus.Desc) {
	ch <- jc.quota
	ch <- jc.usage
}

func (jc *CPUMetrics) Collect(ch chan<- prometheus.Metric) {
	uidCpuInfo := GetSlurmCPUCgroupInfo()
	if len(uidCpuInfo) == 0 {
		ch <- prometheus.MustNewConstMetric(
			jc.usage,
			prometheus.GaugeValue,
			0,
			"",
			"",
		)
		ch <- prometheus.MustNewConstMetric(
			jc.quota,
			prometheus.GaugeValue,
			0,
			"",
			"",
		)
		return
	}
	for _, v := range uidCpuInfo {
		jobInfo, _ := getSlurmJobInfo(v.JobId)
		ch <- prometheus.MustNewConstMetric(
			jc.usage,
			prometheus.GaugeValue,
			v.Usage,
			jobInfo.JobName,
			v.Creator,
		)
		ch <- prometheus.MustNewConstMetric(
			jc.quota,
			prometheus.GaugeValue,
			v.Quota,
			jobInfo.JobName,
			v.Creator,
		)

	}
}

func GetSlurmCPUCgroupInfo() []UidResInfo {
	baseDir := GetSlurmCPUCGroupPath()
	uidDirs, err := os.ReadDir(baseDir)
	if err != nil {
		log.Fatalf("读取 baseDir %s 失败: %v", baseDir, err)
		return nil
	}
	result := make([]UidResInfo, 0)
	for _, uidDir := range uidDirs {
		if !uidDir.IsDir() || !strings.HasPrefix(uidDir.Name(), "uid_") {
			continue
		}
		uidPath := filepath.Join(baseDir, uidDir.Name())
		// 遍历 job 目录
		jobDirs, err := os.ReadDir(uidPath)
		if err != nil {
			log.Errorf("读取 uidPath %s 失败: %v", uidPath, err)
			continue
		}
		for _, jobDir := range jobDirs {
			if !jobDir.IsDir() || !strings.HasPrefix(jobDir.Name(), "job_") {
				continue
			}
			jobPath := filepath.Join(uidPath, jobDir.Name())
			log.Infof("jobPath:%v", jobPath)
			usagePath := filepath.Join(jobPath, "cpuacct.usage")
			percpuPath := filepath.Join(jobPath, "cpuacct.usage_percpu")

			usage, err := readCgroupFile(usagePath)
			if err != nil {
				log.Errorf("读取 %s 失败: %v", usagePath, err)
				continue
			}

			percpu, err := readCgroupFile(percpuPath)
			if err != nil {
				log.Errorf("读取 %s 失败: %v", percpuPath, err)
				continue
			}
			log.Infof("cpu info, uid:%v, usage: %v, percpu: %v", uidPath, usage, percpu)
			fu, _ := strconv.ParseFloat(usage, 64)
			creator, _ := GetUserNameByUid(strings.Split(uidDir.Name(), "uid_")[1])
			uidCpuInfo := UidResInfo{
				Creator: creator,
				JobId:   strings.Split(jobDir.Name(), "job_")[1],
				ResourceInfo: ResourceInfo{
					Usage: fu / 1000000000, //纳秒转成秒
					Quota: GetCpuQuota(percpu),
				},
			}
			result = append(result, uidCpuInfo)
		}
	}
	log.Infof("cpu result:%v", result)
	return result
}
