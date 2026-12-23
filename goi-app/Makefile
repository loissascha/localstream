
web:
	go run github.com/loissascha/goi/cmd/goi-web -serve ./cmd/gui

build-android-tv:
	go run github.com/loissascha/goi/cmd/goi-android \
		-id io.localstream.app \
		-name Localstream \
		-tv \
		-internet \
		-icon ./assets/Logo.png \
		-http-host 192.168.0.100 \
		-abi armeabi-v7a,arm64-v8a \
		-o dist/android/localstream.apk \
		./cmd/gui
