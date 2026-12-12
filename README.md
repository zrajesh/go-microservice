# go-microservice

An order management system built with Go and gRPC. It is split into two services:

- **orders**: owns order data and exposes it over gRPC (`:9000`) and HTTP (`:8000`).
- **kitchen**: calls the orders service over gRPC and shows the orders as an HTML page (`:1000`).

Both services share a single Protobuf contract in `protobuf/orders.proto`.

```
            HTTP :8000                gRPC :9000
 client ───────────────► orders ◄─────────────── kitchen ◄──── browser
                         (store)                  HTTP :1000
```

## Project layout

```
.
├── Makefile
├── protobuf/
│   └── orders.proto         # Service and message definitions
└── services/
    ├── common/
    │   ├── genproto/orders/ # Code generated from orders.proto
    │   └── util/            # JSON request/response helpers
    ├── kitchen/             # Kitchen service (gRPC client + HTML page)
    └── orders/              # Orders service
        ├── handler/orders/  # gRPC and HTTP handlers, input validation
        ├── service/         # Business logic and in-memory store
        └── types/           # Service interfaces
```

## Requirements

- Go 1.27+
- `protoc` (`brew install protobuf` on macOS)
- Go plugins for `protoc`:

```sh
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## Running locally

Start the orders service first, then the kitchen service in a second terminal:

```sh
make run-orders
make run-kitchen
```

Open http://localhost:1000 to see the kitchen page.

To regenerate the Go code after changing `orders.proto`:

```sh
make gen
```

## API

### gRPC: `OrderService` (`localhost:9000`)

| Method | Request | Response |
| --- | --- | --- |
| `CreateOrder` | `customerID`, `productID`, `quantity` | `status` |
| `GetOrders` | `customerID` | list of `Order` for that customer |

Invalid input (any ID or quantity less than 1) returns `InvalidArgument`.

### HTTP: orders service (`localhost:8000`)

`POST /orders` creates an order.

```sh
curl -X POST localhost:8000/orders \
  -d '{"customerID": 42, "productID": 100, "quantity": 2}'
```

```json
{"status":"success"}
```

Returns `400` for invalid JSON, an empty body, a body over 1 MB, or invalid values.

### HTTP: kitchen service (`localhost:1000`)

`GET /?customerID=42` creates a sample order for the customer and lists all of their orders. `customerID` defaults to `42`.

## Notes

- Orders are kept in memory, so they are lost when the orders service restarts.
- Services talk over plaintext gRPC and have no authentication. This is fine for local development; add TLS and auth before deploying anywhere.
