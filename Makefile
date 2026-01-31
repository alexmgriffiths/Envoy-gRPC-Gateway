BUF ?= buf

.PHONY: all proto descriptor up

all: proto

proto:
	$(MAKE) -C services/order proto
	$(MAKE) -C services/inventory proto
	$(MAKE) descriptor

descriptor:
	mkdir -p envoy
	$(BUF) build --as-file-descriptor-set -o envoy/descriptor.pb#format=binpb

up: proto
	docker compose up --build
