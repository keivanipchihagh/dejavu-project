proto:
	bash ./scripts/proto.sh

mocks:
	bash ./scripts/mocks.sh

docker:
	bash ./scripts/docker.sh

test:
	bash ./scripts/test.sh

lint:
	bash ./scripts/lint.sh

hooks:
	git config core.hooksPath .githooks
