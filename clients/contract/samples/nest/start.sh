#!/bin/sh
cd "$(dirname "$0")" || exit
exec node dist/nest/app.js
