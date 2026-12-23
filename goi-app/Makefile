PHONE_APK := dist/android/localstream-phone.apk
TV_APK := dist/android/localstream.apk
IOS_BUNDLE_ID ?= io.localstream.app

.PHONY: web build-android build-android-tv install-android install-android-tv
.PHONY: build-ios install-ios

web:
	go run github.com/loissascha/goi/cmd/goi-web -routes / -serve ./cmd/gui

build-android: APK := $(PHONE_APK)
build-android-tv: APK := $(TV_APK)
build-android-tv: TV_FLAG := -tv
build-android build-android-tv:
	go run github.com/loissascha/goi/cmd/goi-android \
		-id io.localstream.app \
		-name Localstream $(TV_FLAG) \
		-internet \
		-icon ./assets/Logo.png \
		-http-host 192.168.0.100 \
		-abi armeabi-v7a,arm64-v8a \
		-o $(APK) \
		./cmd/gui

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
