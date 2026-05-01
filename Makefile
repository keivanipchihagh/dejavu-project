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
# Also clears any local core.hooksPath override (some setups point it
# at /dev/null to disable hooks; we want the hook to actually run).
hooks:
	@mkdir -p .git/hooks
	@ln -sf ../../scripts/pre-commit.sh .git/hooks/pre-commit
	@chmod +x scripts/pre-commit.sh
	@if git config --local --get core.hooksPath > /dev/null 2>&1; then \
		echo "Note: clearing local core.hooksPath override so the hook can run"; \
		git config --local --unset core.hooksPath; \
	fi
	@echo "Installed pre-commit hook → .git/hooks/pre-commit"

