BUF ?= buf

.PHONY: proto tidy

proto:
	$(BUF) dep update
	$(BUF) generate

tidy:
	go mod tidy

clean:
	rm -rf gen