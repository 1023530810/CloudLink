# Stage 1: 构建前端
FROM node:18-alpine AS frontend
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: 构建后端
FROM golang:1.24-alpine AS backend
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -ldflags="-w -s" -o cloudlink .

# Stage 3: 最终镜像
FROM alpine:latest
RUN apk add --no-cache ca-certificates tzdata \
    && mkdir -p /opt/cloudlink/data
WORKDIR /opt/cloudlink
COPY --from=backend /app/cloudlink ./
EXPOSE 5247
ENTRYPOINT ["/opt/cloudlink/cloudlink"]
