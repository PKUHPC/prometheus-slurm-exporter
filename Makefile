# Get machine arch variables
UNAME_M ?= $(shell uname -m)
ifeq ($(UNAME_M),x86_64)
	ARCH := amd64
endif

ifeq ($(UNAME_M),aarch64)
	ARCH := arm64
endif


build:
	GOOS=linux GOARCH=${ARCH} go build  $(LDFLAGS) -o prometheus-slurm-exporter ./cmd/main.go

test:
	go test