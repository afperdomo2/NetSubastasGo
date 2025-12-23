# App

```sh
protoc --proto_path=proto --go_out=api/bidding --go_opt=paths=source_relative --go-grpc_out=api/bidding --go-grpc_opt=paths=source_relative bidding.proto

protoc --proto_path=proto --go_out=api/catalog --go_opt=paths=source_relative --go-grpc_out=api/catalog --go-grpc_opt=paths=source_relative catalog.proto
```
