386:
	export CC=i686-w64-mingw32-gcc &
	export CXX=i686-w64-mingw32-g++ &
	export CGO_ENABLED=1 &
	GOOS=windows GOARCH=386 go build -ldflags "-s -w" -o main.dll -buildmode=c-shared

x86_64:
	export CC=x86_64-w64-mingw32-gcc 
	export CXX=x86_64-w64-mingw32-g++ 
	export CGO_ENABLED=1 
	GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o main.dll -buildmode=c-shared

so:
	go build -ldflags "-s -w" -o main.so -buildmode=c-shared

proto-go:
	protoc --go_out=./message -I ./message message.proto

proto-cpp:
	protoc --cpp_out=./message -I ./message message.proto

clean:
	rm main.*