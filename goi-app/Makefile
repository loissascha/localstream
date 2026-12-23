PHONE_APK := dist/android/localstream-phone.apk
TV_APK := dist/android/localstream.apk

.PHONY: web build-android build-android-tv install-android install-android-tv

web:
	go run github.com/loissascha/goi/cmd/goi-web -serve ./cmd/gui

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
