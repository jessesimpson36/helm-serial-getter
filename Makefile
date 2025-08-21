
HELM_BIN ?= helm

.PHONY: build install test serve clean

build:
	go build -o client cmd/client/main.go
	go build -o serve cmd/serve/main.go

serve:
	go build -o serve cmd/serve/main.go
	./serve &

install:
	$(HELM_BIN) plugin uninstall serial-getter || true
	$(HELM_BIN) plugin install ./

test:
	$(HELM_BIN) pull serial://tmp/vserial2/test-0.1.0.tgz

clean:
	killall serve
	killall socat
	rm log.txt || true
	rm -rf test || true


