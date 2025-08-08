package job

import (
	"github.com/prometheus/common/log"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// 用于保存每个 job 的 cpu 信息
type ResourceInfo struct {
	Usage float64
	Quota float64
}

type UidResInfo struct {
	Creator string
	JobId   string
	ResourceInfo
}

func isCgroupV2ByFile() bool {
	_, err := os.Stat("/sys/fs/cgroup/cgroup.controllers") // cgroup v2 专有文件
	return err == nil
}

func GetSlurmCPUCGroupPath() string {
	if !isCgroupV2ByFile() {
		return "/sys/fs/cgroup/cpu/slurm"
	}
	return "/sys/fs/cgroup/slurm/"
}

func GetSlurmMemCGroupPath() string {
	if !isCgroupV2ByFile() {
		return "/sys/fs/cgroup/memory/slurm"
	}
	return "/sys/fs/cgroup/slurm/"
}

// 读取 cgroup 文件内容
func readCgroupFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func GetUserNameByUid(uid string) (string, error) {
	cmd := exec.Command("id", "-nu", uid)
	log.Infof("cmd:%v", cmd)
	output, err := cmd.Output()
	if err != nil {
		log.Errorf("get username failed: %s", err)
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func GetCpuQuota(percpu string) (count float64) {
	content := strings.TrimSpace(percpu)
	fields := strings.Fields(content)
	for _, field := range fields {
		val, err := strconv.ParseFloat(field, 64)
		if err != nil {
			log.Errorf("解析失败: %v\n", err)
			continue
		}
		if val != 0 {
			count++
		}
	}
	//log.Infof("count: %v", count)
	return count
}
