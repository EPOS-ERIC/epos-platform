# Protobuf

## Code generation

Run `make generate` (or `make generate-protobuf` from the repo root) with `buf`, `protoc-gen-go`, and `protoc-gen-go-grpc` already on your `PATH`. Use the versions pinned in [`Dockerfile.codegen`](Dockerfile.codegen) to match Tilt and the checked-in output. Run `make lint` to lint with host Buf.

Tilt builds its own toolchain image from `Dockerfile.codegen`.

Both workflows use local plugins and the vendored Protovalidate schema, so generation and lint do not depend on BSR availability or rate limits. To update the schema, use `buf export` with an explicit Protovalidate commit, review the schema and license changes, update `third_party/protovalidate/REVISION`, and regenerate.
