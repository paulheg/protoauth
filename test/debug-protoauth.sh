#!/bin/bash
cd "$(dirname "$0")/../gen-protoauth" || exit 1
dlv debug --headless --listen=:2345 --api-version=2 --log-dest=/dev/stderr . -- "$@"
