

.PHONY: build

build:
	go build -o client cmd/client/main.go
	go build -o serve cmd/serve/main.go

install:
	/home/jesse/code/helm/bin/helm plugin --repository-cache=./cache uninstall serial-getter
	/home/jesse/code/helm/bin/helm plugin --repository-cache=./cache install ./
	/home/jesse/code/helm/bin/helm pull serial://ttyUSB0/example.tgz

serve:
	go build -o serve cmd/serve/main.go
	./serve

