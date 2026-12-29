#!/bin/sh
cd "$(dirname "$0")" || exit
exec ../go/bin/nethttp
