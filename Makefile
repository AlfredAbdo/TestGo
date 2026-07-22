EXE=testgo
WINDOWS=$(EXE)_win_amd64.exe
LINUX=$(EXE)_linux_amd64
MAC_INTEL=$(EXE)_darwin_amd64
MAC_ARM=$(EXE)_darwin_arm64

.PHONY: all clean

all: windows linux mac_intel mac_arm

windows: $(WINDOWS)
linux: $(LINUX)
mac_intel: $(MAC_INTEL)
mac_arm: $(MAC_ARM)

$(WINDOWS):
	env GOOS=windows GOARCH=amd64 go build -v -o $(WINDOWS) -ldflags="-s -w" ./testgo.go

$(LINUX):
	env GOOS=linux GOARCH=amd64 go build -v -o $(LINUX) -ldflags="-s -w" ./testgo.go

$(MAC_INTEL):
	env GOOS=darwin GOARCH=amd64 go build -v -o $(MAC_INTEL) -ldflags="-s -w" ./testgo.go

$(MAC_ARM):
	env GOOS=darwin GOARCH=arm64 go build -v -o $(MAC_ARM) -ldflags="-s -w" ./testgo.go

clean:
	rm -f $(WINDOWS) $(LINUX) $(MAC_INTEL) $(MAC_ARM)