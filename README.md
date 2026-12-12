# go-microservice

An order management system built with Go and gRPC. It is split into two services:

- **orders**: owns order data and exposes it over gRPC and HTTP.
- **kitchen**: a client service that calls the orders service over gRPC and shows the orders.

The services share a single Protobuf contract in `protobuf/orders.proto`.

## Project layout

```
.
├── protobuf/            # Protobuf service definitions
└── services/
    ├── common/
    │   ├── genproto/    # Code generated from the .proto files
    │   └── util/        # Shared HTTP/JSON helpers
    ├── kitchen/         # Kitchen service
    └── orders/          # Orders service
        ├── handler/     # gRPC and HTTP handlers
        ├── service/     # Business logic
        └── types/       # Service interfaces
```

## Requirements

- Go 1.27+
- `protoc` with the `protoc-gen-go` and `protoc-gen-go-grpc` plugins

## Status

Work in progress.
