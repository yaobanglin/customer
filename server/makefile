build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o server-wxrobot
test: build
	scp server-wxrobot root@8.217.107.175:/home/opt/work/server-wxrobot/server-wxrobot
	rm -f server-wxrobot
	ssh root@8.217.107.175 "cd /home/opt/work && ./upx server-wxrobot/server-wxrobot && cd server-wxrobot && ls -ll && docker build -t server-wxrobot:${version} . && echo version=${version} >.env && rm -f server-wxrobot"

BUILD_T="cd /home/ubuntu/server-wxrobot && ls -ll && docker build -t server-wxrobot:1.0.0 . && echo version=1.0.0 >.env && rm -f server-wxrobot && docker-compose up -d && docker system prune -f"
ADDR_T=192.168.64.3
dev: build
	# CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o wxrobot
	scp server-wxrobot ubuntu@${ADDR_T}:/home/ubuntu/server-wxrobot
	rm -f server-wxrobot
	echo ${BUILD_T}
	ssh ubuntu@${ADDR_T} ${BUILD_T}

BUILD_PRO="cd /data/work/server-wxrobot && ls -ll && sudo docker build -t server-wxrobot:${version} . && sudo docker images | grep api-wxrobot && sudo rm -f server-wxrobot && sudo echo version=${version} >.env "
pro: build
	scp server-wxrobot ubuntu@18.162.96.202:/data/work/server-wxrobot
	rm -f server-wxrobot
	ssh ubuntu@18.162.96.202 ${BUILD_PRO}

run:
	go run .

up-all: up up-t