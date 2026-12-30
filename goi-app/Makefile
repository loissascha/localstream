PHONE_APK := dist/android/localstream-phone.apk
TV_APK := dist/android/localstream.apk
ANDROID_KEYSTORE ?= $(HOME)/localstream-release.p12
ANDROID_KEY_ALIAS ?= localstream
ANDROID_BUILD = go run github.com/loissascha/goi/cmd/goi-android \
	-id io.localstream.app -name Localstream \
	-internet -allow-cleartext -icon ./assets/Logo.png
IOS_BUNDLE_ID ?= io.localstream.app
LINUX_ARCH ?= amd64
MACOS_ARCH ?= arm64

.PHONY: web build-android build-android-tv install-android install-android-tv
.PHONY: release-android build-ios install-ios
.PHONY: build-desktop build-linux build-windows build-macos

web:
	go run github.com/loissascha/goi/cmd/goi-web -routes / -serve ./cmd/gui

build-desktop: build-linux build-windows build-macos

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=$(LINUX_ARCH) go build -trimpath \
		-o dist/linux-$(LINUX_ARCH)/localstream ./cmd/gui

# Goi's Windows video backend requires amd64.
build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H=windowsgui" \
		-o dist/windows-amd64/localstream.exe ./cmd/gui

build-macos:
	CGO_ENABLED=0 GOOS=darwin GOARCH=$(MACOS_ARCH) go build -trimpath \
		-o dist/macos-$(MACOS_ARCH)/localstream ./cmd/gui

build-android: APK := $(PHONE_APK)
build-android-tv: APK := $(TV_APK)
build-android-tv: TV_FLAG := -tv
build-android build-android-tv:
	$(ANDROID_BUILD) $(TV_FLAG) -abi armeabi-v7a,arm64-v8a -o $(APK) ./cmd/gui

# One signed APK for phones and TVs. Increase VERSION_CODE for each release.
release-android: SHELL := /bin/bash
release-android:
	@test -n "$(VERSION)" && test -n "$(VERSION_CODE)" || \
		{ echo "Usage: make release-android VERSION=1.0.0 VERSION_CODE=1"; exit 1; }
	@test -f "$(ANDROID_KEYSTORE)" || \
		{ echo "Missing Android keystore: $(ANDROID_KEYSTORE)"; exit 1; }
	@set -e; \
	if [[ -z "$$GOI_ANDROID_STORE_PASS" ]]; then \
		IFS= read -rs -p 'Keystore password: ' GOI_ANDROID_STORE_PASS; echo; \
		export GOI_ANDROID_STORE_PASS; \
	fi; \
	$(ANDROID_BUILD) -tv -abi armeabi-v7a,arm64-v8a,x86_64 \
		-release -format apk \
		-keystore "$(ANDROID_KEYSTORE)" -key-alias "$(ANDROID_KEY_ALIAS)" \
		-version-name "$(VERSION)" -version-code "$(VERSION_CODE)" \
		-o "dist/android/localstream-$(VERSION).apk" ./cmd/gui

install-android: build-android
	adb install -r $(PHONE_APK)

install-android-tv: build-android-tv
	adb install -r $(TV_APK)

install-ios: IOS_RUN := -run
build-ios install-ios:
	@test -n "$(IOS_DEVICE_ID)" && test -n "$(IOS_TEAM_ID)" || \
		{ echo "Set IOS_DEVICE_ID and IOS_TEAM_ID for iPhone signing." >&2; exit 1; }
	mkdir -p dist/ios
	@set -e; tmp=$$(mktemp -d dist/ios/build.XXXXXXXX); \
	trap 'rm -rf "$$tmp"' EXIT; \
	go run github.com/loissascha/goi/cmd/goi-ios \
		-device "$(IOS_DEVICE_ID)" -team "$(IOS_TEAM_ID)" $(IOS_RUN) \
		-id "$(IOS_BUNDLE_ID)" \
		-name Localstream \
		-icon ./assets/Logo.png \
		-http-host 192.168.0.100 \
		-local-network "Stream videos from your Localstream server on this network." \
		-o "$$tmp/Localstream.app" \
		./cmd/gui; \
	rm -rf dist/ios/Localstream.app; \
	mv "$$tmp/Localstream.app" dist/ios/
