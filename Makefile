proto:
	bash ./scripts/generate_proto.bash

mocks:
	bash ./scripts/generate_mocks.bash

docker:
	export DOCKER_BUILDKIT=1
	export COMPOSE_DOCKER_CLI_BUILD=1
	export COMPOSE_BAKE=1
	docker compose up -d --build
