NAME := plimsoll
GO_VERSION := $(shell sed -n 's/^go //p' go.mod)
# govulncheck ships no release binary; go install fetches it by version, pinned by Go's checksum database.
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.10.0
# The commons release whose shared scanning files (scripts/shared.list) this repository copies, and its workarounds.
COMMONS := v0.12.0
# The test map check (commons docs/test-map.md); the pin is bumped by hand.
TEST_MAP := github.com/zh0platform/commons/cmd/test-map@v0.11.0
WORKAROUNDS := github.com/zh0platform/commons/cmd/workarounds@$(COMMONS)
# The release binaries scripts/install-release.sh installs into bin/, pinned per platform: the platform from uname and
# each asset's SHA-256. A bump changes a version and its values together, 7 days after the release; Dependabot does not
# see these pins. Released: golangci-lint 2.15.0 on 2026-10-16, Betterleaks 1.10.1 on 2026-11-12, cosign 3.1.6 on
# 2026-11-25.
PLATFORM := $(shell uname -s | tr '[:upper:]' '[:lower:]')-$(shell uname -m | sed -e 's/^x86_64$$/amd64/' -e 's/^aarch64$$/arm64/')
INSTALL_RELEASE := sh scripts/install-release.sh
GOLANGCI_LINT_VERSION := 2.15.0
GOLANGCI_LINT_SHA256_darwin-amd64 := 767b899a28285e88ded2823d5dcc4bc5ef681173eb2d80f029a7b17ee4ece3b8
GOLANGCI_LINT_SHA256_darwin-arm64 := d1e409481a8ca846c4bc97e781eb5cb1bd5c23353a0b3977a1cbda1b1b6447d5
GOLANGCI_LINT_SHA256_linux-amd64 := 9b7fe6a6bf6334b98decf8d86b11415ea7889afdabdd1959fdce23af2a9ebcea
GOLANGCI_LINT_SHA256_linux-arm64 := b4d8f17068b35ee6060cc2f69a16fb48740d706fbba81661c318649c114a6998
BETTERLEAKS_VERSION := 1.10.1
BETTERLEAKS_SHA256_darwin-amd64 := 1ae2e3885d161918d8ad2e911e205e73f0d9ffba52c85b38126586c52d355ef4
BETTERLEAKS_SHA256_darwin-arm64 := ca91eb3b006f15478411f235b5e2712fb15cea74f6701ebadc2364efe0af1403
BETTERLEAKS_SHA256_linux-amd64 := c174b42d7aa60caf58c0c3e555c0e4bed01fe6b0d99a412bce777b5af4ce913e
BETTERLEAKS_SHA256_linux-arm64 := 62a63199f9f61a6b5e5a6f58f048493db20fbc8c770014f4d903a4d97886e1bf
COSIGN_VERSION := 3.1.6
COSIGN_SHA256_darwin-amd64 := a91eebd5824c1d40a2f3fb730a65f470ec0acf99e5c63dc7b79c322eeb9b5549
COSIGN_SHA256_darwin-arm64 := 0ce6045c42e9f21427b3a8b70d54b130ca35cdd88a38358cc303fc6fec7366ba
COSIGN_SHA256_linux-amd64 := 318a99ade4156a0c4113aa983b46c0a0830fa7896a096c63121ee47b610a94c6
COSIGN_SHA256_linux-arm64 := bbb2ebc765f483cf9fac42da8763dddc2b55b350ee12ea0c44a520a6d6d52334
LINT := bin/golangci-lint
# The zig that builds the grammar modules; internal/parse/grammars/pins.txt records its archives and every module.
ZIG_VERSION := 0.17.1
# Space-separated project-relative paths of agent files that may be committed.
AGENT_FILES_ALLOWED ?= CLAUDE.md
# How many times `make flake` repeats a test: a test that fails one run in ten fails here with a chance of 88%.
COUNT ?= 20
TAGS := -tags integration,e2e,grammars
GO_TEST := go test -count=1 -race -shuffle=on
# Coverage of the three test levels, merged: the packages measured leave out the test helpers.
COVERDIR := $(CURDIR)/bin/cover
COVERPKG = $(shell go list ./... | grep -v -e /snapshottest -e /gitrepotest -e /parsetest | paste -sd, -)
GO_COVER = -cover -coverpkg=$(COVERPKG)

# Succeeds only when this directory is itself a Git top level, never a folder inside a parent repository.
IS_OWN_REPO = top=$$(git rev-parse --show-toplevel 2>/dev/null) && [ "$$(cd "$$top" && pwd -P)" = "$$(pwd -P)" ]

export GOTOOLCHAIN := local
export GOFLAGS := -mod=readonly

.NOTPARALLEL:
.PHONY: fix qa unit integration e2e fuzz cover cover-clean cover-report flake lint vet-windows lint-windows build run hooks check-tools fmt-check vet tidy-check fix-check vuln agent-files test-map workarounds install-golangci-lint install-betterleaks install-cosign betterleaks-version allowlists allowlists-proof secrets-staged secrets-history gosec-entries actions check-scripts sync-scripts grammars grammars-check zig-check

# The secret scans run first: a check that prints source must not run while a secret is in the code.
qa: check-tools allowlists-proof secrets-history fmt-check vet vet-windows lint lint-windows tidy-check fix-check agent-files \
	test-map workarounds check-scripts gosec-entries actions vuln cover

fix: install-golangci-lint
	$(LINT) fmt
	$(LINT) run --fix
	go fix $(TAGS) ./...
	go mod tidy

unit:
	@mkdir -p $(COVERDIR)
	$(GO_TEST) $(GO_COVER) ./... -args -test.gocoverdir=$(COVERDIR)

integration:
	@mkdir -p $(COVERDIR)
	$(GO_TEST) $(GO_COVER) -tags integration -run '^TestIntegration' ./... -args -test.gocoverdir=$(COVERDIR)

# The end-to-end tests build the program with coverage when PLIMSOLL_COVERDIR is set, and the program writes there.
e2e:
	@mkdir -p $(COVERDIR)
	PLIMSOLL_COVERDIR=$(COVERDIR) $(GO_TEST) $(GO_COVER) -tags e2e -run '^TestE2E' ./... -args -test.gocoverdir=$(COVERDIR)

# fuzz first runs the planted target, which must fail on its planted defect (a run that does not fuzz fails here), and
# drops the input it finds. Then every fuzz target on its own for FUZZTIME (go test fuzzes one target per invocation);
# discovery fails closed: a package that does not build, or no target at all, fails the run. A found input is written
# under its package's testdata/fuzz; its fix commits it, and every make unit replays it. The weekly fuzz.yml runs this.
FUZZTIME ?= 1m
fuzz:
	@out=$$(go test -tags fuzzplant -run '^$$' -fuzz '^FuzzPlanted$$' -fuzztime $(FUZZTIME) ./internal/gitrepo 2>&1); status=$$?; \
	rm -r internal/gitrepo/testdata/fuzz/FuzzPlanted 2>/dev/null; echo "$$out" | grep 'planted defect found' && [ $$status -ne 0 ] \
		|| { echo "$$out"; echo "make fuzz: the planted target did not fail on its planted defect"; exit 1; }
	@listed=$$(go test -list '^Fuzz' ./...) || { echo "$$listed"; exit 1; }; \
	targets=$$(echo "$$listed" | awk '/^Fuzz/ { names = names " " $$1; next } /^ok / { n = split(names, t, " "); for (i = 1; i <= n; i++) print $$2, t[i]; names = "" }'); \
	test -n "$$targets" || { echo "make fuzz found no fuzz target"; exit 1; }; \
	echo "$$targets" | while read -r package target; do \
		echo "fuzz $$package $$target"; \
		go test -run '^$$' -fuzz "^$$target$$" -fuzztime $(FUZZTIME) "$$package" || exit 1; \
	done

# cover runs the three levels on fresh coverage data and prints it; qa runs it, so the tests run once.
cover: cover-clean unit integration e2e cover-report

cover-clean:
	rm -rf $(COVERDIR)

# Coverage is information, never a gate: the percentage per package, then the total.
cover-report:
	@go tool covdata percent -i=$(COVERDIR) | sed 's/^[[:space:]]*github.com\/julianzh0\/plimsoll\///' | sort
	@go tool covdata textfmt -i=$(COVERDIR) -o=$(COVERDIR)/profile.txt
	@go tool cover -func=$(COVERDIR)/profile.txt | tail -1

flake:
	@if [ -z "$(TESTS)" ]; then echo "usage: make flake TESTS='<regexp>' [COUNT=20]"; exit 2; fi
	$(GO_TEST) -count=$(COUNT) $(TAGS) -run '$(TESTS)' ./...

lint: check-tools
	$(LINT) run

# lint-windows lints the files only Windows builds, such as the grammar memory of parse.
lint-windows: check-tools
	GOOS=windows $(LINT) run

# grammars builds the grammar modules from the sources pins.txt names and records their hashes; grammars-check
# rebuilds them and fails when one differs from the pins or from the committed file, then fails when a file of
# internal/parse/grammars/memory.txt needs other pages than recorded. Neither is part of qa: they need zig and the
# network.
grammars: zig-check
	sh internal/parse/grammars/build.sh record

grammars-check: zig-check
	sh internal/parse/grammars/build.sh check
	go test -count=1 -tags grammars -run '^TestEachGrammarNeedsWhatTheMemoryTableRecords$$' -v ./internal/parse/

zig-check:
	@[ "$$(zig version 2>/dev/null)" = "$(ZIG_VERSION)" ] || { echo "the grammar modules need zig $(ZIG_VERSION)"; exit 1; }

build:
	go build -trimpath -buildvcs=false -o bin/$(NAME) ./cmd/$(NAME)

run: build
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; exec bin/$(NAME)

hooks:
	@$(IS_OWN_REPO) || { echo "make hooks needs this project to be its own Git repository"; exit 1; }
	git config core.hooksPath .githooks

check-tools: install-golangci-lint install-betterleaks
	@test "$$(go env GOVERSION)" = "go$(GO_VERSION)" || { echo "Go $(GO_VERSION) is required, found $$(go env GOVERSION)"; exit 1; }

fmt-check: install-golangci-lint
	$(LINT) fmt --diff

vet:
	go vet $(TAGS) ./...

# vet-windows checks the Windows build before a push; CI's Windows job runs the tests there, and Windows arm64 only builds.
vet-windows:
	GOOS=windows GOARCH=amd64 go vet $(TAGS) ./...
	GOOS=windows GOARCH=arm64 go build -o /dev/null ./cmd/plimsoll

tidy-check:
	go mod tidy -diff

fix-check:
	go fix -diff $(TAGS) ./...

# Each release platform's build sees its own files (memory_windows.go), and a vulnerable call in one of them is found
# only for that GOOS, so the check runs once per system. go install builds the tool for this host.
vuln:
	GOBIN=$(CURDIR)/bin go install $(GOVULNCHECK)
	for os in linux darwin windows; do echo "govulncheck GOOS=$$os"; GOOS=$$os bin/govulncheck ./... || exit 1; done

# Workaround markers, a stated basis for every limit, and no choice notes (commons' workarounds). The one limit is
# fuzz.yml's timeout-minutes: it bounds a job that nothing else ends short of GitHub's six hours.
workarounds:
	go run $(WORKAROUNDS) -limits-max 1 -choices-max 0

test-map:
	go run $(TEST_MAP)

agent-files:
	@$(IS_OWN_REPO) && mode=git || mode=scan; \
	if [ "$$mode" = git ]; then \
		found=$$(git ls-files -- ':(top,glob)**/CLAUDE.md' ':(top,glob)**/AGENTS.md' ':(top,glob)**/.claude' ':(top,glob)**/.claude/**' ':(top,glob)**/.cursor' ':(top,glob)**/.cursor/**' ':(top,glob)**/.vscode/tasks.json') || { echo "agent-files: could not list tracked files"; exit 1; }; \
	else \
		found=$$(find . -name .git -prune -o ! -type d \( -name CLAUDE.md -o -name AGENTS.md -o -name .claude -o -name .cursor -o -path '*/.claude/*' -o -path '*/.cursor/*' -o -path '*/.vscode/tasks.json' \) -print) || { echo "agent-files: could not scan files"; exit 1; }; \
		found=$$(printf '%s\n' "$$found" | sed 's|^\./||'); \
	fi; \
	status=0; set -f; IFS=$$(printf '\n_'); IFS=$${IFS%_}; \
	for file in $$found; do \
		allowed=no; \
		for entry in $(AGENT_FILES_ALLOWED); do [ "$$file" = "$$entry" ] && allowed=yes; done; \
		if [ "$$allowed" = no ]; then echo "unlisted agent file: $$file"; status=1; fi; \
	done; \
	exit $$status

# $(call TOOL,name,sha256,url[,member]) installs bin/<name> from its pin unless bin/<name> exists and its marker
# bin/.<name>.pin holds that pin. The marker goes before an install and comes back only after it succeeded, so a changed
# pin, a return to an earlier one, another host's bin/ or a missing binary reinstall. Every target runs the installed
# path, never a binary found on PATH.
TOOL = test -n "$(2)" || { echo "$(1): no pinned build for $(PLATFORM)"; exit 1; }; \
	if [ ! -x bin/$(1) ] || [ "$$(cat bin/.$(1).pin 2>/dev/null)" != "$(2)" ]; then \
		rm -f bin/.$(1).pin && $(INSTALL_RELEASE) $(1) bin "$(3)" "$(2)" $(4) && echo "$(2)" >bin/.$(1).pin; fi

install-golangci-lint:
	@$(call TOOL,golangci-lint,$(GOLANGCI_LINT_SHA256_$(PLATFORM)),https://github.com/golangci/golangci-lint/releases/download/v$(GOLANGCI_LINT_VERSION)/golangci-lint-$(GOLANGCI_LINT_VERSION)-$(PLATFORM).tar.gz,golangci-lint-$(GOLANGCI_LINT_VERSION)-$(PLATFORM)/golangci-lint)

install-betterleaks:
	@$(call TOOL,betterleaks,$(BETTERLEAKS_SHA256_$(PLATFORM)),https://github.com/betterleaks/betterleaks/releases/download/v$(BETTERLEAKS_VERSION)/betterleaks_$(BETTERLEAKS_VERSION)_$(subst -,_,$(subst amd64,x64,$(PLATFORM))).tar.gz,betterleaks)

# The CI jobs that check the MCP bundle and publish it put bin/ on their PATH for mcpb/publisher.sh.
install-cosign:
	@$(call TOOL,cosign,$(COSIGN_SHA256_$(PLATFORM)),https://github.com/sigstore/cosign/releases/download/v$(COSIGN_VERSION)/cosign-$(PLATFORM))

# The pinned binary commons' secret scripts run.
export BETTERLEAKS = $(CURDIR)/bin/betterleaks

# The secret scans run only the pinned build and never download it: a commit without it fails with the install line.
betterleaks-version:
	@out=$$("$(BETTERLEAKS)" version 2>&1) && printf '%s\n' "$$out" | grep -qxF '$(BETTERLEAKS_VERSION)' \
		|| { echo "betterleaks $(BETTERLEAKS_VERSION) is required at $(BETTERLEAKS): run make install-betterleaks"; exit 1; }

# The allow lists (commons README, "Allow lists"): canonical, none expired, no other ignore file, and the probe fires.
allowlists: betterleaks-version
	@sh scripts/check-allowlists.sh

# Each fixture in test/allowlists must fail the allow-list check with the cause its first line names.
allowlists-proof:
	@for fixture in test/allowlists/*; do \
		cause=$$(sed -n '1s/^# expect: //p' "$$fixture"); \
		out=$$(sh scripts/check-allowlists.sh "$$fixture" 2>&1) && status=0 || status=$$?; \
		if [ -z "$$cause" ] || [ $$status -ne 1 ] || ! printf '%s\n' "$$out" | grep -qF "$$cause"; then \
			printf '%s\n' "$$out"; echo "the allow-list check did not flag $$fixture with its expected cause"; exit 1; fi; \
	done

# Scans what is staged for the commit being made (the pre-commit hook).
secrets-staged: allowlists
	@sh scripts/scan-secrets.sh staged

# The root commit, which the scan's range SCAN_SINCE..HEAD leaves out. Its content was scanned in full when the scans
# began (2026-12-07) and holds one finding, a test value of internal/shape/explain_test.go, triaged in the closure record
# of the story that set it. Moving it forward would skip history without an allow-list entry, so the scan refuses any
# other value.
SCAN_SINCE := 8a867c59dc028aba6cd1555b286d6afb719fa6be

# Scans every commit since SCAN_SINCE that HEAD reaches; it needs the whole history (CI checks out at full depth).
secrets-history: allowlists
	@test "$(SCAN_SINCE)" = "$$(git rev-list --max-parents=0 HEAD)" \
		|| { echo "SCAN_SINCE is the root commit; a finding gets an allow-list entry, not a later start"; exit 1; }
	@sh scripts/scan-secrets.sh history $(SCAN_SINCE)

# Every gosec exception, in .golangci.yml or a nolint comment, carries an ID, a reason and an expiry, and no other form
# silences gosec (internal/cmd/gosec-entries).
gosec-entries:
	@packages=$$(go list $(TAGS) -f '{{.Dir}}' ./...) && printf '%s\n' "$$packages" | go run ./internal/cmd/gosec-entries .golangci.yml

# The workflows use only GitHub's own actions, pinned by commit; every other tool is a pinned release binary. Every line
# that has uses as a key, outside a whole-line comment, must be one of those two in block style.
actions:
	@files=$$(git ls-files '.github/workflows/*.yml' '.github/workflows/*.yaml') && test -n "$$files" && \
	awk '$$0 !~ /^[[:space:]]*#/ && $$0 ~ /(^|[^[:alnum:]_-])["'"'"']?uses["'"'"']?[[:space:]]*:/ && \
		$$0 !~ /^[[:space:]]*(- )?uses: actions\/(checkout|setup-go)@[0-9a-f]{40}([[:space:]]+(#.*)?)?$$/ \
		{ print FILENAME ":" FNR ": " $$0; found = 1 } END { exit found }' $$files \
		|| { echo "actions: only actions/checkout and actions/setup-go, pinned by commit; install other tools with make"; exit 1; }

# The commons files scripts/shared.list names, from the commons release COMMONS, never from a replace or a workspace.
COMMONS_FILES = dir=$$(GOWORK=off GOFLAGS=-mod=mod go mod download -json github.com/zh0platform/commons@$(COMMONS) | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$$/\1/p') && \
	{ [ -n "$$dir" ] && [ -f "$$dir/scripts/shared.list" ]; } || { echo "$@: commons $(COMMONS) has no scripts/shared.list"; exit 1; }

# Fails on any byte of a listed file that differs from commons'.
check-scripts:
	@$(COMMONS_FILES); status=0; \
	while read -r path; do \
		if [ ! -f "$$path" ]; then echo "check-scripts: $$path missing"; status=1; \
		elif ! cmp -s "$$dir/$$path" "$$path"; then echo "check-scripts: $$path differs"; status=1; fi; \
	done < "$$dir/scripts/shared.list"; \
	[ $$status -eq 0 ] || { echo "check-scripts: not commons' $(COMMONS) copy; run make sync-scripts"; exit 1; }

# Copies the listed files from commons, mode 0644, the list last. It removes nothing: a file the old list named and the
# new one does not is printed and left to a person.
sync-scripts:
	@$(COMMONS_FILES); \
	while read -r path; do \
		case $$path in /*|..|../*|*/..|*/../*) echo "sync-scripts: $$path is not a plain relative path"; exit 1 ;; scripts/shared.list) continue ;; esac; \
		install -d "$$(dirname "$$path")" && install -m 0644 "$$dir/$$path" "$$path" || exit 1; \
	done < "$$dir/scripts/shared.list"; \
	stale=$$([ ! -f scripts/shared.list ] || LC_ALL=C comm -23 scripts/shared.list "$$dir/scripts/shared.list"); \
	install -m 0644 "$$dir/scripts/shared.list" scripts/shared.list && \
	for path in $$stale; do echo "no longer canonical: $$path (left in place)"; done
