VERSION=-X main.version=1.0.3
dll:
	CC=i686-w64-mingw32-gcc \
	CXX=i686-w64-mingw32-g++ \
	CGO_ENABLED=1 \
	GOOS=windows \
	GOARCH=386 \
	go build -ldflags "-s -w ${VERSION}" -o libclient.dll -buildmode=c-shared
	upx -9 libclient.dll
	# cp libclient.dll ../version/Debug
	# cp libclient.dll ../version/Release
	mv libclient.dll ../build

amd64:
	CC=x86_64-w64-mingw32-gcc \
	CXX=x86_64-w64-mingw32-g++ \
	CGO_ENABLED=1 \
	GOOS=windows \
	GOARCH=amd64 \
	go build -ldflags "-s -w ${VERSION}" -o libclient.dll -buildmode=c-shared

exe:
	CC=i686-w64-mingw32-gcc \
	CXX=i686-w64-mingw32-g++ \
	CGO_ENABLED=1 \
	GOOS=windows \
	GOARCH=386 \
	go build -ldflags "-s -w ${VERSION}" -o libclient.exe
	upx -9 libclient.exe

so:
	go build -ldflags "-s -w ${VERSION}" -o libclient.so -buildmode=c-shared

run: 
	go run -ldflags "-s -w ${VERSION}" .
	
clean:
	rm libclient.*
	rm client