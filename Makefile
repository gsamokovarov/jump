NAME = jump
DESCRIPTION = "Jump helps you navigate faster by learning your habits."
HOMEPAGE = https://github.com/gsamokovarov/jump
AUTHOR = "Genadi Samokovarov"
LICENSE = MIT

VERSION = 0.69.0
DIST = dist

.PHONY: build
build:
	@env CGO_ENABLED=0 go build -o jump

.PHONY: build.linux
build.linux:
	@env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -o $(DIST)/jump

.PHONY: build.linux.arm
build.linux.arm:
	@env GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -buildvcs=false -o $(DIST)/jump

.PHONY: build.arm
build.arm:
	@env GOARCH=arm64 go build -o jump

.PHONY: build.windows
build.windows:
	@env GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -o $(DIST)/jump.exe

.PHONY: build.osx
build.osx:
	@env GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -o $(DIST)/jump

.PHONY: build.osx.arm
build.osx.arm:
	@env GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -buildvcs=false -o $(DIST)/jump

.PHONY: test
test:
	@go test ./... -cover

.PHONY: lint
lint:
	@go vet ./... && go fix -diff ./...

.PHONY: clean
clean:
	@rm -rf jump jump.exe $(DIST)

.PHONY: pkg
pkg:
	@rm -rf $(DIST)
	@$(MAKE) --no-print-directory pkg.deb pkg.rpm pkg.linux pkg.deb.arm pkg.rpm.arm pkg.linux.arm pkg.windows pkg.osx pkg.osx.arm
	@$(MAKE) --no-print-directory verify

.PHONY: verify
verify:
	@cd $(DIST) && ../support/verify.sh $(VERSION)

.PHONY: pkg.deb
pkg.deb: man build.linux
	@env VERSION=$(VERSION) ARCH=amd64 nfpm package --config nfpm.yaml --packager deb --target $(DIST)/

.PHONY: pkg.deb.arm
pkg.deb.arm: man build.linux.arm
	@env VERSION=$(VERSION) ARCH=arm64 nfpm package --config nfpm.yaml --packager deb --target $(DIST)/

.PHONY: pkg.rpm
pkg.rpm: man build.linux
	@env VERSION=$(VERSION) ARCH=amd64 nfpm package --config nfpm.yaml --packager rpm --target $(DIST)/

.PHONY: pkg.rpm.arm
pkg.rpm.arm: man build.linux.arm
	@env VERSION=$(VERSION) ARCH=arm64 nfpm package --config nfpm.yaml --packager rpm --target $(DIST)/

.PHONY: pkg.linux
pkg.linux: build.linux
	@mv $(DIST)/jump $(DIST)/jump_linux_amd64_binary

.PHONY: pkg.linux.arm
pkg.linux.arm: man build.linux.arm
	@mv $(DIST)/jump $(DIST)/jump_linux_arm_binary

.PHONY: pkg.windows
pkg.windows: man build.windows
	@mv $(DIST)/jump.exe $(DIST)/jump_windows_amd64_binary.exe

.PHONY: pkg.osx
pkg.osx: build.osx
	@mv $(DIST)/jump $(DIST)/jump_osx

.PHONY: pkg.osx.arm
pkg.osx.arm: build.osx.arm
	@mv $(DIST)/jump $(DIST)/jump_osx_arm64

.PHONY: man
man: ronn
	@ronn ./man/jump.1.ronn --style=dark
	@cp ./man/jump.1 ./man/j.1

.PHONY: ronn
ronn:
	@which ronn > /dev/null || gem install ronn-ng
