package service

import (
	"io/ioutil"
	"os"
	"testing"
)

func TestSchedulerMetrics(t *testing.T) {
	// Read the input data from a file
	file, err := os.Open("test_data/sdiag.txt")
	if err != nil {
		t.Fatalf("Can not open test data: %v", err)
	}
	data, err := ioutil.ReadAll(file)
	t.Logf("%+v", ParseSchedulerMetrics(data))
}

func TestSchedulerGetMetrics(t *testing.T) {
	t.Logf("%+v", SchedulerGetMetrics())
}
