package main

import (
	"flag"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/log"
	"net/http"
	cluster "prometheus-slurm-exporter/service/cluster"
	"prometheus-slurm-exporter/service/job"
)

var listenAddress = flag.String(
	"listen-address",
	":8080",
	"The address to listen on for HTTP requests.")

var gpuAcct = flag.Bool(
	"gpus-acct",
	false,
	"Enable GPUs accounting")
var role = flag.String(
	"role",
	"node",
	"slurm-exporter role; cluster or node",
)

func main() {
	flag.Parse()

	// Turn on GPUs accounting only if the corresponding command line option is set to true.
	if *gpuAcct {
		prometheus.MustRegister(cluster.NewGPUsCollector()) // from gpus.go
	}
	if *role == "node" {
		job.Init()
		prometheus.MustRegister(job.NewCPUsCollector())
		prometheus.MustRegister(job.NewMemCollector())
		prometheus.MustRegister(job.NewAcceleratorCollector())
	} else if *role == "cluster" {
		prometheus.MustRegister(cluster.NewAccountsCollector())   // from accounts.go
		prometheus.MustRegister(cluster.NewCPUsCollector())       // from cpus.go
		prometheus.MustRegister(cluster.NewNodesCollector())      // from nodes.go
		prometheus.MustRegister(cluster.NewNodeCollector())       // from node.go
		prometheus.MustRegister(cluster.NewPartitionsCollector()) // from partitions.go
		prometheus.MustRegister(cluster.NewQueueCollector())      // from queue.go
		prometheus.MustRegister(cluster.NewSchedulerCollector())  // from scheduler.go
		prometheus.MustRegister(cluster.NewFairShareCollector())  // from sshare.go
		prometheus.MustRegister(cluster.NewUsersCollector())      // from users.go
	} else {
		log.Fatal("Invalid role flag")
	}

	// The Handler function provides a default handler to expose metrics
	// via an HTTP server. "/metrics" is the usual endpoint for that.
	log.Infof("Starting Server: %s", *listenAddress)
	log.Infof("GPUs Accounting: %t", *gpuAcct)
	log.Infof("Slurm-Exporter Role: %s", *role)
	http.Handle("/metrics", promhttp.Handler())
	log.Fatal(http.ListenAndServe(*listenAddress, nil))
}
