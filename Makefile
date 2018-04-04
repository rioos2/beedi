#// Copyright (c) 2018 Rio Advancement Inc.
#
#
#
#   You may obtain a copy of the License at
#
#
#
#
#   distributed under the License is distributed on an "AS IS" BASIS,
#   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
#   See the License for the specific language governing permissions and
#   limitations under the License.
###############################################################################
# Makefile to compile RioCorp packages.
# lists all the dependencies for test, prod and we can run a go build aftermath.
###############################################################################

GOPATH  := $(GOPATH):$(shell pwd)/../../../../

MKDIR_P := mkdir -p

RM_DIR := rm -r

OUT_DIR := _outputs

HOOK_DIR = ./.hooks
PRE_COMMIT := pre-commit
GIT_PRE_COMMIT := ./.git/hooks

GO           := GO15VENDOREXPERIMENT=1 go
# Remove FIRST_GOPATH
# FIRST_GOPATH := $(firstword $(subst :, ,$(shell $(GO) env GOPATH)))
PROMU   := $(HOME)/.go/bin/promu
PREFIX  ?= $(shell pwd)

define HG_ERROR

FATAL: you need mercurial (hg) to download vertice dependencies.
       Check README.md for details


endef

define PRE_COMMIT_MISSING_ERROR

FATAL: you need add pre-commit (./.hooks/pre-commit) to git hooks (./.git/hooks/).
       Check README.md for details
endef


define GIT_ERROR

FATAL: you need git to download vertice dependencies.
       Check README.md for details
endef

define BZR_ERROR

FATAL: you need bazaar (bzr) to download vertice dependencies.
       Check README.md for details
endef

.PHONY: all check-path hg git bzr pre-commit test #  get-code get

all: check-path _out_dir _go_clean build pre-commit

# build: check-path get _go_test _rio_beedi _rio_magudi _rio_scheduler

build: check-path  _out_dir _rio_magudi _rio_scheduler _rio_nodelet _rio_gulpd _rio_prometheus _rio_storlet # _rio_beedi

clean: _go_clean _out_dir_clean

nodelet: _go_clean _rio_nodelet

controller: _go_clean _rio_magudi

scheduler: _go_clean  _rio_scheduler

executer: _go_clean _rio_beedi

gulp: _go_clean _rio_gulpd

prometheus: _go_clean _rio_prometheus

storlet: _go_clean _rio_storlet

# It does not support GOPATH with multiple paths.
check-path:
ifndef GOPATH
	@echo "FATAL: you must declare GOPATH environment variable, for more"
	@echo "       details, please check README.md file and/or"
	@echo "       http://golang.org/cmd/go/#GOPATH_environment_variable"
	@exit 1
endif
	@exit 0

get: hg git bzr pre-commit get-code godep

hg:
	$(if $(shell hg), , $(error $(HG_ERROR)))

git:
	$(if $(shell git), , $(error $(GIT_ERROR)))

bzr:
	$(if $(shell bzr), , $(error $(BZR_ERROR)))

pre-commit:
ifeq (,$(wildcard ./.git/hooks/pre-commit))
	cp -f $(HOOK_DIR)/$(PRE_COMMIT) $(GIT_PRE_COMMIT)
	chmod +x $(GIT_PRE_COMMIT)/$(PRE_COMMIT)
endif

get-code:
	rm -rf ~/.go
	go get $(GO_EXTRAFLAGS) -u -d -t -insecure ./...

godep:
	go get $(GO_EXTRAFLAGS) github.com/tools/godep
	godep restore ./...

_go_test:
	go clean $(GO_EXTRAFLAGS) ./...
	go test $(GO_EXTRAFLAGS) -covermode=count -coverpkg=all ./...

_go_clean: pre-commit
	go clean $(GO_EXTRAFLAGS) ./...

_out_dir:
	$(MKDIR_P) $(OUT_DIR)

_out_dir_clean:
	rm -rf ~/.go
	$(RM_DIR) $(OUT_DIR)

promu:
	@echo ">> fetching promu"
	@GOOS=$(shell uname -s | tr A-Z a-z) \
	GOARCH=$(subst x86_64,amd64,$(patsubst i%86,386,$(shell uname -m))) \
	$(GO) get -u github.com/prometheus/promu

_rio_prometheus: promu
	@echo ">> building binaries"
	@echo "$(FIRST_GOPATH) -- > $(PROMU)"
	@echo ">>"$(PROMU) build --prefix $(PREFIX)
	@$(PROMU) build --prefix $(PREFIX)
	#rm -f _outputs/rioos-prometheus
	#go build $(GO_EXTRAFLAGS) -ldflags="-X main.date=$(shell date +%Y-%m-%d_%H:%M:%S%Z) -X main.commit=$(shell commit=`git rev-parse HEAD`; echo $$commit)" -o _outputs/rioos-prometheus ./cmd/prometheus

_rio_beedi:
	rm -f _outputs/rioos-executor
	go build $(GO_EXTRAFLAGS) -ldflags="-X main.date=$(shell date +%Y-%m-%d_%H:%M:%S%Z) -X main.version=$(shell cat VERSION) -X main.commit=$(shell commit=`git rev-parse HEAD`; echo $$commit)" -o _outputs/rioos-executor ./cmd/rio-executor

_rio_magudi:
	rm -f _outputs/rioos-controller-manager
	go build $(GO_EXTRAFLAGS) -ldflags="-X main.date=$(shell date +%Y-%m-%d_%H:%M:%S%Z) -X main.version=$(shell cat VERSION) -X main.commit=$(shell commit=`git rev-parse HEAD`; echo $$commit)" -o _outputs/rioos-controller-manager ./cmd/rio-controller-manager

_rio_scheduler:
	rm -f _outputs/rioos-scheduler
	go build $(GO_EXTRAFLAGS) -ldflags="-X main.date=$(shell date +%Y-%m-%d_%H:%M:%S%Z) -X main.version=$(shell cat VERSION) -X main.commit=$(shell commit=`git rev-parse HEAD`; echo $$commit)" -o _outputs/rioos-scheduler ./cmd/rio-scheduler

_rio_nodelet:
	rm -f _outputs/rioos-nodelet
	go build $(GO_EXTRAFLAGS) -ldflags="-X main.date=$(shell date +%Y-%m-%d_%H:%M:%S%Z) -X main.version=$(shell cat VERSION) -X main.commit=$(shell commit=`git rev-parse HEAD`; echo $$commit)" -o _outputs/rioos-nodelet ./cmd/rio-nodelet

_rio_gulpd:
	rm -f _outputs/rioos-gulpd
	go build $(GO_EXTRAFLAGS) -ldflags="-X main.date=$(shell date +%Y-%m-%d_%H:%M:%S%Z) -X main.version=$(shell cat VERSION) -X main.commit=$(shell commit=`git rev-parse HEAD`; echo $$commit)" -o _outputs/rioos-gulpd ./cmd/rio-gulpd

_rio_storlet:
	rm -f _outputs/rioos-storlet
	go build $(GO_EXTRAFLAGS) -ldflags="-X main.date=$(shell date +%Y-%m-%d_%H:%M:%S%Z) -X main.version=$(shell cat VERSION) -X main.commit=$(shell commit=`git rev-parse HEAD`; echo $$commit)" -o _outputs/rioos-storlet ./cmd/rio-storlet

_rio_beedi_start:
	./exec/start.sh executor

_rio_magudi_start:
	./exec/start.sh controller-manager

_rio_scheduler_start:
	./exec/start.sh scheduler

_rio_nodelet_start:
	./exec/start.sh nodelet

_rio_gulpd_start:
	./exec/start.sh gulpd

_rio_storlet_start:
	./exec/start.sh storlet

#test: _go_test _out_dir_clean _out_dir _rio_beedi _rio_magudi _rio_scheduler _rio_beedi_start _rio_magudi_start _rio_scheduler_start

test: _go_test _out_dir_clean _rio_magudi _rio_scheduler _rio_nodelet _rio_gulpd _rio_prometheus #  _rio_storlet  _rio_magudi_start _rio_scheduler_start _rio_nodelet_start _rio_gulpd_start

testb: _go_test _out_dir _rio_beedi _rio_beedi_start

testm: _go_test _out_dir _rio_magudi _rio_magudi_start

tests: _go_test _out_dir _rio_scheduler _rio_scheduler_start

testn: _go_test _out_dir _rio_nodelet _rio_nodelet_start

testp: _out_dir _rio_prometheus

testsl: _go_test _out_dir _rio_storlet


_install_deadcode: git
	go get $(GO_EXTRAFLAGS) github.com/remyoudompheng/go-misc/deadcode

deadcode: _install_deadcode
	@go list ./... | sed -e 's;github.com/megamsys/vertice/;;' | xargs deadcode
