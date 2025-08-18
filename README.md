# grpc-gen-kit
grpc-gen-kit is a starter kit for building Go gRPC services, providing a ready-to-use project structure, Makefile for common tasks, and basic utilities to quickly launch new services.

---

## Features

- Standardized project structure for Go gRPC services
- Ready-to-use Makefile for generating code, building, and running services
- Basic utilities for logging, configuration, and error handling
- Easy integration with new services

---
## Pre-build Steps

1. **Create a Go project**:
   ```bash
   mkdir my-service && cd my-service
   go mod init github.com/yourusername/my-service
2. Create proto directory:
    ```bash
    mkdir -p api/<your_service_name>
    touch api/<your_service_name>/<your_service_name>.proto
3. Fill out your .proto file according to the requirements below.

# Proto requirements
1. Specify syntax and package:
     ```proto
    syntax = "proto3";
    package your_service_name;
2. Optional imports for common types, example:
    ```proto
   import "google/api/annotations.proto";
   import "google/protobuf/timestamp.proto";
3. Define your service and RPC methods:
    ```proto
   service YourServiceName {
      rpc MethodName(RequestType) returns (ResponseType);
   }
4. Define request and response message types:
    ```proto
   message RequestType {
      string example_field = 1;
   }

    message ResponseType {
       string result = 1;
    }
5. Set Go package for generated code (optional but recommended):
    ```proto
    option go_package = "github.com/yourusername/my-service/pkg/api/your_service_name";
6. Follow proto3 rules: unique field numbers, valid identifiers, correct type usage.
