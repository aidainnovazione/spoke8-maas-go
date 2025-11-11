.PHONY: sqlc-generate proto proto-otp proto-trip-manager proto-notification-manager release publish

sqlc-generate:
	@sqlc generate

PROTO_DIR=proto
PROTO_OUT=internal/pb
THIRD_PARTY_DIR=third_party
GRPC_GATEWAY_DIR=$(shell cygpath -u "$(shell go list -m -f '{{.Dir}}' github.com/grpc-ecosystem/grpc-gateway/v2)")

proto-otp:
	@protoc \
		-I $(PROTO_DIR) \
		-I $(GRPC_GATEWAY_DIR) \
		--go_out=. \
		--go-grpc_out=. \
		--grpc-gateway_out=. \
		--openapiv2_out=cmd/otp/assets/swagger \
		--openapiv2_opt=allow_merge=true,merge_file_name=transit-feed \
		$(PROTO_DIR)/otp/**/*.proto

proto-trip-manager:
	@protoc \
		-I $(PROTO_DIR) \
		-I $(GRPC_GATEWAY_DIR) \
		--go_out=. \
		--go-grpc_out=. \
		--grpc-gateway_out=. \
		--openapiv2_out=cmd/trip-manager/assets/swagger \
		--openapiv2_opt=allow_merge=true,merge_file_name=trip-manager \
		$(PROTO_DIR)/trip-manager/**/*.proto

proto-notification-manager:
	@protoc \
		-I $(PROTO_DIR) \
		-I $(GRPC_GATEWAY_DIR) \
		--go_out=. \
		--go-grpc_out=. \
		--grpc-gateway_out=. \
		--openapiv2_out=cmd/notification-manager/assets/swagger \
		--openapiv2_opt=allow_merge=true,merge_file_name=transit-feed \
		$(PROTO_DIR)/notification-manager/**/*.proto

release:
	goreleaser release --snapshot --clean

publish:
	goreleaser --clean --skip=validate --skip=announce