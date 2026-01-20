#
# api generation
#
generate:
	go generate ./tools/v0/... && go mod tidy

#
# api viewing
#
view:
	docker run \
		-p 8080:8080 \
		-e SWAGGER_JSON=/config/openapi.yaml \
		-v $$(pwd)/tools/v0/api.yaml:/config/openapi.yaml \
		swaggerapi/swagger-ui
