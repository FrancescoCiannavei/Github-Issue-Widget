# Simple Makefile for a Go project

BINARY_NAME := app
BIN_DIR := bin
APP_ID := com.ciannavei.issuewidget

# Android toolchain. Override on the command line if your SDK lives elsewhere.
ANDROID_HOME ?= $(HOME)/Library/Android/sdk
ANDROID_NDK_HOME ?= $(shell ls -d $(HOME)/Library/Android/sdk/ndk/* 2>/dev/null | sort -V | tail -1)
FYNE ?= $(shell go env GOPATH)/bin/fyne

export ANDROID_HOME
export ANDROID_NDK_HOME

# Build the application
all: build test

build:
	@echo "Building..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(BINARY_NAME) .

# Run the application
run:
	@go run .

# Package a macOS .app bundle
package-darwin:
	@echo "Packaging for macOS..."
	@mkdir -p $(BIN_DIR)
	@$(FYNE) package -os darwin --release
	@rm -rf $(BIN_DIR)/Issue\ Widget.app
	@mv Issue\ Widget.app $(BIN_DIR)/

# Package a debug APK for arm64 devices only
package-android:
	@echo "Packaging for Android arm64 (NDK: $(ANDROID_NDK_HOME))..."
	@mkdir -p $(BIN_DIR)
	@$(FYNE) package -os android/arm64 -app-id $(APP_ID)
	@mv Issue_Widget.apk $(BIN_DIR)/

# Package a fat APK covering every ABI, including x86 emulators
package-android-all:
	@echo "Packaging for Android (all ABIs)..."
	@mkdir -p $(BIN_DIR)
	@$(FYNE) package -os android -app-id $(APP_ID)
	@mv Issue_Widget.apk $(BIN_DIR)/

# Install the APK on a connected device or running emulator
install-android: package-android
	@$(ANDROID_HOME)/platform-tools/adb install -r $(BIN_DIR)/Issue_Widget.apk

# Test the application
test:
	@echo "Testing..."
	@go test ./... -v

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)

.PHONY: all build run test clean package-darwin package-android package-android-all install-android
