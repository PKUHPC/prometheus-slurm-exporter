package job

import (
	"fmt"
	"github.com/patrickmn/go-cache"
	"github.com/prometheus/common/log"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var (
	SlurmJobCache     *cache.Cache
	DefaultExpiration time.Duration = 60 * time.Minute
)

type SlurmJobInfo struct {
	JobID   string
	JobName string
	User    string
	CPU     string
	Memory  string
	GPU     string
	Pids    []string
}

func Init() {
	SlurmJobCache = cache.New(DefaultExpiration, 30*time.Minute)
	//提前缓存job信息
	for _, v := range GetSlurmCPUCgroupInfo() {
		go func() {
			_, _ = getSlurmJobInfo(v.JobId)
		}()
	}
}

func getSlurmJobInfo(jobID string) (*SlurmJobInfo, error) {
	if job, found := SlurmJobCache.Get(jobID); found {
		log.Infof("cache hit for job info: %v", job)
		return job.(*SlurmJobInfo), nil
	}

	cmd := exec.Command("scontrol", "show", "job", jobID)
	output, err := cmd.Output()
	if err != nil {
		log.Errorf("scontrol failed: %v", err)
		return nil, fmt.Errorf("scontrol failed: %v", err)
	}

	content := string(output)

	job := &SlurmJobInfo{JobID: jobID}

	// 基础字段
	fields := map[string]*string{
		`JobName=(\S+)`:     &job.JobName,
		`UserId=([^(,\s]+)`: &job.User,
	}

	for pattern, target := range fields {
		re := regexp.MustCompile(pattern)
		match := re.FindStringSubmatch(content)
		if len(match) > 1 {
			*target = match[1]
		}
	}

	// GPU 卡数匹配
	// 先匹配 gres/gpu=数字
	reGPU1 := regexp.MustCompile(`gres/gpu=(\d+)`)
	if match := reGPU1.FindStringSubmatch(content); len(match) > 1 {
		job.GPU = match[1]
	} else {
		// 如果没有，再匹配 Gres=gpu(:型号)?:数字
		reGPU2 := regexp.MustCompile(`Gres=gpu(?:[:A-Za-z0-9_-]+)?:([0-9]+)`)
		if match := reGPU2.FindStringSubmatch(content); len(match) > 1 {
			job.GPU = match[1]
		}
	}

	// 获取进程 PID
	if pids, err := GetSlurmJobPid(jobID); err == nil && pids != nil {
		job.Pids = pids
	}

	SlurmJobCache.Set(jobID, job, DefaultExpiration)
	log.Infof("job cache: %v", SlurmJobCache)
	return job, nil
}

func GetSlurmJobPid(jobID string) (pids []string, err error) {
	cmd := exec.Command("sstat", "-j", fmt.Sprintf("%s.batch", jobID), "--format=PID", "--noheader")
	output, err := cmd.Output()
	if err != nil {
		log.Errorf("scontrol failed: %v", err)
		return nil, fmt.Errorf("scontrol failed: %v", err)
	}
	line := strings.TrimSpace(string(output))
	line = strings.ReplaceAll(line, " ", "")
	pids = strings.Split(line, ",")
	return pids, nil
}
