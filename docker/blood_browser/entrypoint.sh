#!/bin/bash
set -e

cleanup() {
    kill $BLOOD_PID $SOCAT_PID 2>/dev/null
    wait $BLOOD_PID $SOCAT_PID 2>/dev/null
}
trap cleanup SIGTERM SIGINT

socat TCP-LISTEN:9223,fork,reuseaddr TCP:127.0.0.1:9222 &
SOCAT_PID=$!

BLOOD_ARGS_DEFAULT=(
    serve
    --cdp
    --host=127.0.0.1
    --port=9222
)

if [ -n "$PROXY" ]; then
    BLOOD_ARGS_DEFAULT+=(--proxy-server="$PROXY")
fi

/usr/local/bin/blood-browser "${BLOOD_ARGS_DEFAULT[@]}" &
BLOOD_PID=$!
wait $BLOOD_PID
