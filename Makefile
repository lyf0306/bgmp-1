GIN_MODE := release
PORT_NUM := $(shell lsof -i | grep 8765 | awk -F ' ' '{print $$2}')

run: FORCE
ifneq ($(PORT_NUM),)
	kill -9 $(PORT_NUM)
endif
	swag init
	go build
	mv bgmp /home/test/bgmp-dir
	# cp  /home/test/bgmp-dir
	export GIN_MODE=$(GIN_MODE);cd /home/test/bgmp-dir;./bgmp > gin.log &


FORCE:
