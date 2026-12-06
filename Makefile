# Build and test the MapReduce module.
# From repo root: make mr

VERB=-v
RACE=-race
VER=$(shell go version | grep -q 'go1.17.[012345]'; echo $$?)

.PHONY: mr mr-build check-version .FORCE

mr: .FORCE check-version mr-build
	cd src/core && go test $(VERB) $(RACE) $(RUN)

mr-build: .FORCE check-version
	cd src && go build $(RACE) -o main/mrsequential main/mrsequential.go
	cd src && go build $(RACE) -o main/mrcoordinator main/mrcoordinator.go
	cd src && go build $(RACE) -o main/mrworker main/mrworker.go
	(cd src/apps && go build $(RACE) -buildmode=plugin wc.go) || exit 1
	(cd src/apps && go build $(RACE) -buildmode=plugin indexer.go) || exit 1
	(cd src/apps && go build $(RACE) -buildmode=plugin mtiming.go) || exit 1
	(cd src/apps && go build $(RACE) -buildmode=plugin rtiming.go) || exit 1
	(cd src/apps && go build $(RACE) -buildmode=plugin jobcount.go) || exit 1
	(cd src/apps && go build $(RACE) -buildmode=plugin early_exit.go) || exit 1
	(cd src/apps && go build $(RACE) -buildmode=plugin crash.go) || exit 1
	(cd src/apps && go build $(RACE) -buildmode=plugin nocrash.go) || exit 1

check-version:
ifeq ($(VER), 0)
	@echo '*** Turning off -race since it may not work on a Mac'
	$(eval RACE := $(shell echo ""))
endif

.FORCE: