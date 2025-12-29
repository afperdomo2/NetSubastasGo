# App

API
<http://localhost:8080>

Swagger
<http://localhost:8080/swagger/index.html>

```sh
protoc --proto_path=proto --go_out=api/bidding --go_opt=paths=source_relative --go-grpc_out=api/bidding --go-grpc_opt=paths=source_relative bidding.proto

protoc --proto_path=proto --go_out=api/catalog --go_opt=paths=source_relative --go-grpc_out=api/catalog --go-grpc_opt=paths=source_relative catalog.proto
```

```sh
go run github.com/swaggo/swag/cmd/swag@latest init -g services/api-gateway/cmd/main.go --output services/api-gateway/docs
```

```sh
docker-compose -f docker-compose.dev.yaml up -d

docker-compose -f docker-compose.dev.yaml up -d --build

docker-compose -f docker-compose.dev.yaml up -d --build catalog-service
```
