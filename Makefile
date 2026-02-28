.PHONY: build-web build clean

# 构建前端
build-web:
	cd web && npm install && npm run build

# 构建完整项目（前端 + 后端）
build: build-web
	CGO_ENABLED=0 go build -o cloudlink .

# 清理构建产物
clean:
	rm -f cloudlink
	rm -rf web/dist
