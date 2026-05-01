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

# Install the repo's pre-commit hook into .git/hooks. Run once per
# clone — symlinks the script so future updates land automatically.
hooks:
	@mkdir -p .git/hooks
	@ln -sf ../../scripts/pre-commit.sh .git/hooks/pre-commit
	@chmod +x scripts/pre-commit.sh
	@echo "Installed pre-commit hook → .git/hooks/pre-commit"
