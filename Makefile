proto:
	bash ./scripts/proto.bash

mocks:
	bash ./scripts/mocks.bash

docker:
	export DOCKER_BUILDKIT=1
	export COMPOSE_DOCKER_CLI_BUILD=1
	export COMPOSE_BAKE=1
	docker compose up -d --build

test:
	bash ./scripts/test.sh

lint:
	bash ./scripts/lint.sh
