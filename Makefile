generate:
	go generate ./tools/... && go mod tidy

swagger:
	docker run \
		-p 8080:8080 \
		-e SWAGGER_JSON=/config/openapi.yaml \
		-v $$(pwd)/tools/v0.yaml:/config/openapi.yaml \
		swaggerapi/swagger-ui

run:
	go run main.go