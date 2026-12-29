#!/bin/sh
cd "$(dirname "$0")" || exit
exec node app.ts
