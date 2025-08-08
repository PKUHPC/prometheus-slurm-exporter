package job

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type MemoryMetrics struct {
	usage *prometheus.Desc
	quota *prometheus.Desc
}

func NewMemCollector() *MemoryMetrics {
	return &MemoryMetrics{
		usage: prometheus.NewDesc(
			"slurm_job_memory_usage",
			"Usage Memory",
			[]string{"job_name", "creator"},
			nil,
		),
		quota: prometheus.NewDesc(
			"slurm_job_memory_quota",
			"Quota Memory",
			[]string{"job_name", "creator"},
			nil,
		),
	}
}

// Send all metric descriptions

func (mm *MemoryMetrics) Describe(ch chan<- *prometheus.Desc) {
	ch <- mm.quota
	ch <- mm.usage
}

func (mm *MemoryMetrics) Collect(ch chan<- prometheus.Metric) {
	uidMemInfo := GetSlurmMemCgroupInfo()
	if len(uidMemInfo) == 0 {
		ch <- prometheus.MustNewConstMetric(
			mm.usage,
			prometheus.GaugeValue,
			0,
			"",
			"",
		)
		ch <- prometheus.MustNewConstMetric(
			mm.quota,
			prometheus.GaugeValue,
			0,
			"",
			"",
		)
	}
	for _, v := range uidMemInfo {
		jobInfo, _ := getSlurmJobInfo(v.JobId)
		ch <- prometheus.MustNewConstMetric(
			mm.usage,
			prometheus.GaugeValue,
			v.Usage,
			jobInfo.JobName,
			v.Creator,
		)
		ch <- prometheus.MustNewConstMetric(
			mm.quota,
			prometheus.GaugeValue,
			v.Quota,
			jobInfo.JobName,
			v.Creator,
		)

	}
}

func GetSlurmMemCgroupInfo() []UidResInfo {
	baseDir := GetSlurmMemCGroupPath()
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
			usagePath := filepath.Join(jobPath, "memory.usage_in_bytes")
			quotaPath := filepath.Join(jobPath, "memory.limit_in_bytes")

			usageMemory, err := readCgroupFile(usagePath)
			if err != nil {
				log.Errorf("读取 %s 失败: %v", usagePath, err)
				continue
			}

			quotaMemory, err := readCgroupFile(quotaPath)
			if err != nil {
				log.Errorf("读取 %s 失败: %v", quotaPath, err)
				continue
			}
			log.Infof("memory info, uid:%v, usage: %v, quota: %v", uidPath, usageMemory, quotaMemory)
			fu, _ := strconv.ParseFloat(usageMemory, 64)
			fq, _ := strconv.ParseFloat(quotaMemory, 64)
			creator, _ := GetUserNameByUid(strings.Split(uidDir.Name(), "uid_")[1])
			uidCpuInfo := UidResInfo{
				Creator: creator,
				JobId:   strings.Split(jobDir.Name(), "job_")[1],
				ResourceInfo: ResourceInfo{
					Usage: fu / 1024,
					Quota: fq / 1024,
				},
			}
			result = append(result, uidCpuInfo)
		}
	}
	log.Infof("memory result:%v", result)
	return result
}
