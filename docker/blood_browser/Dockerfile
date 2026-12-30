FROM ghcr.io/context-dot-dev/blood-browser

USER root

RUN apt-get update && apt-get install -y --no-install-recommends \
    dumb-init \
    socat \
    && rm -rf /var/lib/apt/lists/*

COPY docker/blood_browser/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENV HOME=/tmp

EXPOSE 9222 9223

USER 65534:65534

ENTRYPOINT ["/usr/bin/dumb-init", "--"]
CMD ["/entrypoint.sh"]
