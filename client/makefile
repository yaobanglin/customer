VERSION=-X main.version=1.0.5
dll:
	CC=i686-w64-mingw32-gcc \
	CXX=i686-w64-mingw32-g++ \
	CGO_ENABLED=1 \
	GOOS=windows \
	GOARCH=386 \
	go build -tags 'wxchat' -ldflags "-s -w ${VERSION}" -o libclient.dll -buildmode=c-shared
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
	go build -tags 'wxchat' -ldflags "-s -w ${VERSION}" -o libclient.dll -buildmode=c-shared

exe:
	CC=i686-w64-mingw32-gcc \
	CXX=i686-w64-mingw32-g++ \
	CGO_ENABLED=1 \
	GOOS=windows \
	GOARCH=386 \
	go build -tags 'wxchat' -ldflags "-s -w ${VERSION}" -o libclient.exe
	upx -9 libclient.exe

so:
	go build -tags 'wxchat' -ldflags "-s -w ${VERSION}" -o libclient.so -buildmode=c-shared

run: 
	go run -tags 'whatsapp' -ldflags "-s -w ${VERSION}" .

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags 'whatsapp' -ldflags "-s -w" -o whatsapp-client
	upx -9 whatsapp-client

test: build
	scp whatsapp-client root@8.217.107.175:/home/opt/work/whatsapp-client/
	rm -f whatsapp-client
	ssh root@8.217.107.175 "cd /home/opt/work/whatsapp-client && ls -ll && docker build -t whatsapp-client:${version} . && echo version=${version} >.env && rm -f whatsapp-client"

clean:
	rm libclient.*
	rm client