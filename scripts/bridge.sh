#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
sdk=${ANDROID_HOME:?Set ANDROID_HOME}
bt=${BT:-$sdk/build-tools/35.0.0}
jar=${JAR:-$sdk/platforms/android-35/android.jar}
mkdir "$tmp/out"
if [ -f "$sdk/ecj.jar" ];then
 java -jar "$sdk/ecj.jar" -nowarn -1.8 -proc:none -bootclasspath "$jar:$bt/core-lambda-stubs.jar" -d "$tmp" hotspot/VioletAP.java
else
 javac -encoding UTF-8 -source 8 -target 8 -bootclasspath "$jar:$bt/core-lambda-stubs.jar" -d "$tmp" hotspot/VioletAP.java
fi
java -cp "$bt/lib/d8.jar" com.android.tools.r8.D8 --min-api 30 --lib "$jar" --output "$tmp/out" "$tmp"/*.class
cp "$tmp/out/classes.dex" ota/hotspot.dex
