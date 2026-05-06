.PHONY: proto

PROTO_DIR=proto

proto:
	protoc \
	-I=$(PROTO_DIR) \
	--go_out=$(PROTO_DIR) \
	--go-grpc_out=$(PROTO_DIR) \
	--go_opt=paths=source_relative \
	--go-grpc_opt=paths=source_relative \
	$(shell find $(PROTO_DIR) -name "*.proto")