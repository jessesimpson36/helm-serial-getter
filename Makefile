

.PHONY: build install test serve clean

build:
	go build -o client cmd/client/main.go
	go build -o serve cmd/serve/main.go

serve:
	go build -o serve cmd/serve/main.go
	./serve &

install:
	/home/jesse/code/helm/bin/helm plugin uninstall serial-getter || true
	/home/jesse/code/helm/bin/helm plugin install ./

test:
	/home/jesse/code/helm/bin/helm pull serial://tmp/vserial2/test-0.1.0.tgz

clean:
	killall serve
	killall socat

