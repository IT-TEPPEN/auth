#!/bin/sh
cd "$(dirname "$0")" || exit
exec dotnet bin/Release/net10.0/Sample.dll --urls "http://127.0.0.1:$PORT"
