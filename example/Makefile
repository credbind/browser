GO ?= go

HOST_OS := $(shell $(GO) env GOHOSTOS)
HOST_ARCH := $(shell $(GO) env GOHOSTARCH)
EXE := $(if $(filter windows,$(HOST_OS)),.exe,)
OUTPUT := bin/$(HOST_OS)-$(HOST_ARCH)/open$(EXE)

.PHONY: all build

all: build

build:
	mkdir -p $(dir $(OUTPUT))
	GOOS=$(HOST_OS) GOARCH=$(HOST_ARCH) $(GO) build -o $(OUTPUT) ./open
	@echo "built $(OUTPUT)"
