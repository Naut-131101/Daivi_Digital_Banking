# Đóng gói backend Go thành image Docker (Render dùng file này để build và chạy backend)
# Bước 1: build ra 1 file chạy duy nhất (schema.sql đã được nhúng sẵn vào file chạy)
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -mod=vendor -trimpath -ldflags="-s -w" -o /daivi .

# Bước 2: image chạy gọn nhẹ, có chứng chỉ HTTPS và múi giờ Việt Nam
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Ho_Chi_Minh
COPY --from=build /daivi /daivi
EXPOSE 8080
CMD ["/daivi"]
