#!/bin/sh
set -e

./app migrate --no-interaction
exec ./app serve --host 0.0.0.0 --port "${PORT:-8080}"
