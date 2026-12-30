BROWSER_VARIANT := $(or $(BROWSER_VARIANT),$(shell sed -n 's/^BROWSER_VARIANT=//p' .env 2>/dev/null),default)
VARIANTS := default optimized selkies headless nokk blood_browser

compose-up: check-variant
	docker compose up -d

check-variant:
	@test -f docker/$(BROWSER_VARIANT)/Dockerfile || { echo "Unknown BROWSER_VARIANT=$(BROWSER_VARIANT); expected: $(VARIANTS)" >&2; exit 1; }

compose-down:
	docker compose down

.PHONY: compose-up compose-down check-variant

image-build-default:
	docker build -f docker/default/Dockerfile -t yvv4docker/browser-chromium:default .

image-build-optimized:
	docker build -f docker/optimized/Dockerfile -t yvv4docker/browser-chromium:optimized .

image-build-selkies:
	docker build -f docker/selkies/Dockerfile -t yvv4docker/browser-chromium:selkies .

image-build-headless:
	docker build -f docker/headless/Dockerfile -t yvv4docker/browser-chromium:headless .

image-build-nokk:
	docker build -f docker/nokk/Dockerfile -t yvv4docker/browser-chromium:nokk .

image-build-blood_browser:
	docker build -f docker/blood_browser/Dockerfile -t yvv4docker/browser-chromium:blood_browser .

image-push:
	docker push yvv4docker/browser-chromium:latest

image-pull:
	docker pull yvv4docker/browser-chromium:latest

image-remove:
	docker rmi yvv4docker/browser-chromium:default yvv4docker/browser-chromium:optimized yvv4docker/browser-chromium:selkies yvv4docker/browser-chromium:headless yvv4docker/browser-chromium:nokk yvv4docker/browser-chromium:blood_browser

check:
	curl -s http://localhost:9222/json/version
