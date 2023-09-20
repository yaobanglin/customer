build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o api-wxrobot
test: build
	scp api-wxrobot root@8.217.107.175:/home/opt/work/api-wxrobot
	rm -f api-wxrobot
	ssh root@8.217.107.175 "cd /home/opt/work && ./upx api-wxrobot/api-wxrobot && cd api-wxrobot && ls -ll && docker build -t api-wxrobot:${version} . && echo version=${version} >.env && rm -f api-wxrobot"

BUILD_T="cd /home/ubuntu/api-wxrobot && ls -ll && docker build -t api-wxrobot:1.0.0 . && echo version=1.0.0 >.env && docker-compose up -d && docker system prune -f"
ADDR_T=192.168.64.3
dev: build
	scp api-wxrobot ubuntu@${ADDR_T}:/home/ubuntu/api-wxrobot
	rm -f api-wxrobot
	echo ${BUILD_T}
	ssh ubuntu@${ADDR_T} ${BUILD_T}

BUILD_PRO="cd /data/work/api-wxrobot && ls -ll && sudo docker build -t api-wxrobot:${version} . && sudo docker images | grep api-wxrobot && sudo rm -f api-wxrobot && sudo echo version=${version} >.env "
pro: build
	scp api-wxrobot ubuntu@18.162.96.202:/data/work/api-wxrobot
	rm -f api-wxrobot
	ssh ubuntu@18.162.96.202 ${BUILD_PRO}

run:
	go run .

up-all: up up-t