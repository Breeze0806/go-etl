IBM_DB_HOME := ${GOPATH}/src/github.com/ibmdb/clidriver
DB2_PACKAGE := db2
DB2_CONTAIN := $(findstring $(DB2_PACKAGE),$(IGNORE_PACKAGES))
ifdef DB2_HOME
	IBM_DB_HOME=${DB2_HOME}
else
	export LD_LIBRARY_PATH=${IBM_DB_HOME}/lib
endif
export GO15VENDOREXPERIMENT=1
export GO111MODULE=on
export CGO_CFLAGS=-I${IBM_DB_HOME}/include
export CGO_LDFLAGS=-L${IBM_DB_HOME}/lib
export IBM_DB_DOWNLOAD_URL=https://public.dhe.ibm.com/ibmdl/export/pub/software/data/db2/drivers/odbc_cli/v11.5.6/linuxx64_odbc_cli.tar.gz

.PHONY: all
all: lint release test

.PHONY: dependencies
dependencies:
	@echo "IGNORE_PACKAGES: ${IGNORE_PACKAGES}"
ifneq ($(DB2_CONTAIN), $(DB2_PACKAGE))
	@echo "Installing db2 lib..."
	git clone -b v0.4.5 --depth=1 https://github.com/ibmdb/go_ibm_db ${GOPATH}/src/github.com/ibmdb/go_ibm_db
	cd ${GOPATH}/src/github.com/ibmdb/go_ibm_db/installer && go run setup.go
endif
	@echo "Installing test dependencies..."
	go mod tidy

.PHONY: lint
lint:
	@rm -rf lint.log
	@echo "Checking format..."
	@find . -name '*.go' | xargs gofmt -w -s
	@echo "Checking vet..."
	@go vet ./... 2>&1 | tee -a lint.log
	@echo "Checking license..."
	@go run tools/license/main.go -c

.PHONY: test
test:
	@go test ./...

.PHONY: cover
cover:
	@sh cover.sh

.PHONY: release
release:
	@echo "Generate..."
	go generate ./...
	@echo "Build... ${CGO_CFLAGS} ${CGO_LDFLAGS}"
	cd cmd/datax && go build -ldflags="-s -w" && cd ../..
	@echo "Release..."
	go run tools/datax/release/main.go

# The desktop user interface. It is a separate Go module that needs Go 1.27
# or later, because the MyGo framework requires it.
#
# The generation step needs the module graph of the root module to be
# complete. GOFLAGS=-mod=mod lets the go command complete it, the same way
# "make dependencies" does.
.PHONY: ui
ui:
	@echo "Generate..."
	IGNORE_PACKAGES=$(if $(IGNORE_PACKAGES),$(IGNORE_PACKAGES),db2) GOFLAGS=-mod=mod go generate ./...
	@echo "Build..."
	cd cmd/etlui && go build -o ../../release/bin/go-etl-ui . && cd ../..
	@echo "Done. Run release/bin/go-etl-ui"

.PHONY: ui-test
ui-test:
	cd cmd/etlui && go test ./... && cd ../..
.PHONY: doc
doc:
	@godoc -http=:6080
